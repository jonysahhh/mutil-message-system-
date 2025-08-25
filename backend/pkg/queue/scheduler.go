// scheduler.go
package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
)

// PriorityScheduler 平滑加权轮询调度器
type PriorityScheduler struct {
	manager    *Manager
	queues     []*QueueWeight
	mutex      sync.RWMutex
	running    bool
	stopChan   chan struct{}
	workerPool *PriorityWorkerPool
	config     *SchedulerConfig
}

// QueueWeight 队列权重配置
type QueueWeight struct {
	Name            string         `json:"name"`
	Weight          int            `json:"weight"`           // 配置权重
	CurrentWeight   int            `json:"current_weight"`   // 当前权重
	EffectiveWeight int            `json:"effective_weight"` // 有效权重
	MaxWorkers      int            `json:"max_workers"`      // 最大工作者数量
	CurrentWorkers  int            `json:"current_workers"`  // 当前工作者数量
	Priority        model.Priority `json:"priority"`         // 优先级枚举
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	ScheduleInterval     time.Duration `json:"schedule_interval"`      // 调度间隔
	WorkerAdjustInterval time.Duration `json:"worker_adjust_interval"` // 工作者调整间隔
	MaxTotalWorkers      int           `json:"max_total_workers"`      // 最大总工作者数
	MinWorkersPerQueue   int           `json:"min_workers_per_queue"`  // 每个队列最小工作者数
}

// NewPriorityScheduler 创建优先级调度器
func NewPriorityScheduler(manager *Manager, config *SchedulerConfig) *PriorityScheduler {
	if config == nil {
		config = &SchedulerConfig{
			ScheduleInterval:     100 * time.Millisecond,
			WorkerAdjustInterval: 5 * time.Second,
			MaxTotalWorkers:      50,
			MinWorkersPerQueue:   1,
		}
	}

	scheduler := &PriorityScheduler{
		manager:  manager,
		stopChan: make(chan struct{}),
		config:   config,
		queues: []*QueueWeight{
			{
				Name:            "urgent_priority",
				Weight:          20,
				EffectiveWeight: 20,
				MaxWorkers:      10,
				CurrentWorkers:  2,
				Priority:        model.PriorityUrgent,
			},
			{
				Name:            "high_priority",
				Weight:          10,
				EffectiveWeight: 10,
				MaxWorkers:      8,
				CurrentWorkers:  2,
				Priority:        model.PriorityHigh,
			},
			{
				Name:            "medium_priority",
				Weight:          5,
				EffectiveWeight: 5,
				MaxWorkers:      5,
				CurrentWorkers:  1,
				Priority:        model.PriorityMedium,
			},
			{
				Name:            "low_priority",
				Weight:          2,
				EffectiveWeight: 2,
				MaxWorkers:      3,
				CurrentWorkers:  1,
				Priority:        model.PriorityLow,
			},
		},
	}

	scheduler.workerPool = NewPriorityWorkerPool(scheduler)
	return scheduler
}

// Start 启动调度器
func (s *PriorityScheduler) Start(ctx context.Context) error {
	s.mutex.Lock()
	if s.running {
		s.mutex.Unlock()
		return fmt.Errorf("scheduler already running")
	}
	s.running = true
	s.mutex.Unlock()

	logger.Info("Priority scheduler starting...")

	// 启动工作者池
	if err := s.workerPool.Start(ctx); err != nil {
		return fmt.Errorf("failed to start worker pool: %w", err)
	}

	// 启动调度循环
	go s.scheduleLoop(ctx)

	// 启动工作者调整循环
	go s.workerAdjustLoop(ctx)

	// 启动监控循环
	go s.monitorLoop(ctx)

	logger.Info("Priority scheduler started successfully")
	return nil
}

// Stop 停止调度器
func (s *PriorityScheduler) Stop(ctx context.Context) error {
	s.mutex.Lock()
	if !s.running {
		s.mutex.Unlock()
		return nil
	}
	s.running = false
	s.mutex.Unlock()

	logger.Info("Priority scheduler stopping...")

	// 停止调度循环
	close(s.stopChan)

	// 停止工作者池
	if err := s.workerPool.Stop(ctx); err != nil {
		logger.Error("Failed to stop worker pool: %v", err)
	}

	logger.Info("Priority scheduler stopped")
	return nil
}

// GetNextQueue 平滑加权轮询算法获取下一个队列
func (s *PriorityScheduler) GetNextQueue() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(s.queues) == 0 {
		return ""
	}

	var selected *QueueWeight
	totalWeight := 0

	// 计算总权重并选择当前权重最大的队列
	for _, queue := range s.queues {
		// 增加当前权重
		queue.CurrentWeight += queue.EffectiveWeight
		totalWeight += queue.EffectiveWeight

		// 选择当前权重最大的队列
		if selected == nil || queue.CurrentWeight > selected.CurrentWeight {
			selected = queue
		}
	}

	if selected == nil {
		return ""
	}

	// 减少被选中队列的当前权重
	selected.CurrentWeight -= totalWeight

	return selected.Name
}

// scheduleLoop 调度循环
func (s *PriorityScheduler) scheduleLoop(ctx context.Context) {
	ticker := time.NewTicker(s.config.ScheduleInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.scheduleNextTask(ctx)
		}
	}
}

// scheduleNextTask 调度下一个任务
func (s *PriorityScheduler) scheduleNextTask(ctx context.Context) {
	queueName := s.GetNextQueue()
	if queueName == "" {
		return
	}

	// 检查队列是否有消息
	queue, err := s.manager.GetQueue(queueName)
	if err != nil {
		return
	}

	stats, err := queue.GetStats(ctx)
	if err != nil || stats.Length == 0 {
		return
	}

	// 通知工作者池处理消息
	s.workerPool.ScheduleTask(queueName)
}

// workerAdjustLoop 工作者调整循环
func (s *PriorityScheduler) workerAdjustLoop(ctx context.Context) {
	ticker := time.NewTicker(s.config.WorkerAdjustInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.adjustWorkers(ctx)
		}
	}
}

// adjustWorkers 动态调整工作者数量
func (s *PriorityScheduler) adjustWorkers(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	totalWorkers := 0
	for _, queue := range s.queues {
		totalWorkers += queue.CurrentWorkers
	}

	for _, queue := range s.queues {
		queueObj, err := s.manager.GetQueue(queue.Name)
		if err != nil {
			continue
		}

		stats, err := queueObj.GetStats(ctx)
		if err != nil {
			continue
		}

		desiredWorkers := s.calculateDesiredWorkers(queue, stats, totalWorkers)

		if desiredWorkers != queue.CurrentWorkers {
			s.workerPool.AdjustWorkers(queue.Name, desiredWorkers)
			queue.CurrentWorkers = desiredWorkers
			logger.Debug("Adjusted workers for queue %s: %d -> %d",
				queue.Name, queue.CurrentWorkers, desiredWorkers)
		}
	}
}

// calculateDesiredWorkers 计算期望的工作者数量
func (s *PriorityScheduler) calculateDesiredWorkers(queue *QueueWeight, stats *QueueStats, totalWorkers int) int {
	// 基础工作者数量基于权重比例
	totalWeight := 0
	for _, q := range s.queues {
		totalWeight += q.Weight
	}

	baseWorkers := (queue.Weight * s.config.MaxTotalWorkers) / totalWeight
	if baseWorkers < s.config.MinWorkersPerQueue {
		baseWorkers = s.config.MinWorkersPerQueue
	}

	// 根据队列长度动态调整
	if stats.Length > 100 {
		baseWorkers = int(float64(baseWorkers) * 1.5) // 增加50%
	} else if stats.Length > 500 {
		baseWorkers = baseWorkers * 2 // 翻倍
	} else if stats.Length > 1000 {
		baseWorkers = baseWorkers * 3 // 三倍
	}

	// 不超过队列最大工作者数量
	if baseWorkers > queue.MaxWorkers {
		baseWorkers = queue.MaxWorkers
	}

	// 确保总工作者数量不超过限制
	if totalWorkers-queue.CurrentWorkers+baseWorkers > s.config.MaxTotalWorkers {
		baseWorkers = s.config.MaxTotalWorkers - totalWorkers + queue.CurrentWorkers
	}

	if baseWorkers < s.config.MinWorkersPerQueue {
		baseWorkers = s.config.MinWorkersPerQueue
	}

	return baseWorkers
}

// monitorLoop 监控循环
func (s *PriorityScheduler) monitorLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.logSchedulerStats(ctx)
		}
	}
}

// logSchedulerStats 记录调度器统计信息
func (s *PriorityScheduler) logSchedulerStats(ctx context.Context) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	logger.Info("=== Priority Scheduler Stats ===")
	totalWorkers := 0

	for _, queue := range s.queues {
		queueObj, err := s.manager.GetQueue(queue.Name)
		if err != nil {
			continue
		}

		stats, err := queueObj.GetStats(ctx)
		if err != nil {
			continue
		}

		totalWorkers += queue.CurrentWorkers

		logger.Info("Queue: %s | Weight: %d | Current: %d | Workers: %d/%d | Length: %d | Processing: %d",
			queue.Name, queue.Weight, queue.CurrentWeight,
			queue.CurrentWorkers, queue.MaxWorkers,
			stats.Length, stats.Processing)
	}

	logger.Info("Total Workers: %d/%d", totalWorkers, s.config.MaxTotalWorkers)
	logger.Info("================================")
}

// GetSchedulerStats 获取调度器统计信息
func (s *PriorityScheduler) GetSchedulerStats(ctx context.Context) (*SchedulerStats, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := &SchedulerStats{
		QueueStats:   make(map[string]*QueueSchedulerStats),
		TotalWorkers: 0,
		MaxWorkers:   s.config.MaxTotalWorkers,
		IsRunning:    s.running,
		StartTime:    time.Now(), // 这里应该记录实际启动时间
	}

	for _, queue := range s.queues {
		queueObj, err := s.manager.GetQueue(queue.Name)
		if err != nil {
			continue
		}

		queueStats, err := queueObj.GetStats(ctx)
		if err != nil {
			continue
		}

		stats.QueueStats[queue.Name] = &QueueSchedulerStats{
			Name:            queue.Name,
			Weight:          queue.Weight,
			CurrentWeight:   queue.CurrentWeight,
			EffectiveWeight: queue.EffectiveWeight,
			CurrentWorkers:  queue.CurrentWorkers,
			MaxWorkers:      queue.MaxWorkers,
			QueueLength:     queueStats.Length,
			ProcessingCount: queueStats.Processing,
			Priority:        queue.Priority,
		}

		stats.TotalWorkers += queue.CurrentWorkers
	}

	return stats, nil
}

// SchedulerStats 调度器统计信息
type SchedulerStats struct {
	QueueStats   map[string]*QueueSchedulerStats `json:"queue_stats"`
	TotalWorkers int                             `json:"total_workers"`
	MaxWorkers   int                             `json:"max_workers"`
	IsRunning    bool                            `json:"is_running"`
	StartTime    time.Time                       `json:"start_time"`
}

// QueueSchedulerStats 队列调度统计信息
type QueueSchedulerStats struct {
	Name            string         `json:"name"`
	Weight          int            `json:"weight"`
	CurrentWeight   int            `json:"current_weight"`
	EffectiveWeight int            `json:"effective_weight"`
	CurrentWorkers  int            `json:"current_workers"`
	MaxWorkers      int            `json:"max_workers"`
	QueueLength     int64          `json:"queue_length"`
	ProcessingCount int64          `json:"processing_count"`
	Priority        model.Priority `json:"priority"`
}

// AdjustQueueWeight 动态调整队列权重
func (s *PriorityScheduler) AdjustQueueWeight(queueName string, newWeight int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, queue := range s.queues {
		if queue.Name == queueName {
			oldWeight := queue.Weight
			queue.Weight = newWeight
			queue.EffectiveWeight = newWeight

			logger.Info("Adjusted queue %s weight: %d -> %d", queueName, oldWeight, newWeight)
			return nil
		}
	}

	return fmt.Errorf("queue %s not found", queueName)
}

// HandleUrgentMessage 处理紧急消息（临时提升权重）
func (s *PriorityScheduler) HandleUrgentMessage(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, queue := range s.queues {
		if queue.Name == "urgent_priority" {
			// 临时提升紧急队列权重
			queue.EffectiveWeight = queue.Weight * 3

			logger.Info("Temporarily boosted urgent queue weight to %d", queue.EffectiveWeight)

			// 30秒后恢复权重
			time.AfterFunc(30*time.Second, func() {
				s.mutex.Lock()
				queue.EffectiveWeight = queue.Weight
				s.mutex.Unlock()
				logger.Info("Restored urgent queue weight to %d", queue.Weight)
			})

			break
		}
	}
}
