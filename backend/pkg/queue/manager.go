package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"github.com/redis/go-redis/v9"
)

// Manager 队列管理器
type Manager struct {
	redisClient          *redis.Client
	queues               map[string]*Queue
	queuesMutex          sync.RWMutex
	workers              map[string]*Worker
	workersMutex         sync.RWMutex
	running              bool
	stopChan             chan struct{}
	config               *config.QueueConfig
	priorityScheduler    *PriorityScheduler
	usePriorityScheduler bool

	// 消息处理器映射
	handlers      map[string]MessageHandler
	handlersMutex sync.RWMutex
}

// NewManager 创建队列管理器
func NewManager(redisClient *redis.Client) *Manager {
	config := config.GetConfig().Queue
	manager := &Manager{
		redisClient:          redisClient,
		queues:               make(map[string]*Queue),
		workers:              make(map[string]*Worker),
		stopChan:             make(chan struct{}),
		config:               &config,
		usePriorityScheduler: config.EnablePriorityScheduler,
		handlers:             make(map[string]MessageHandler),
	}

	// 创建优先级调度器
	if manager.usePriorityScheduler && config.SchedulerConfig != nil {
		schedulerConfig := &SchedulerConfig{
			ScheduleInterval:     config.SchedulerConfig.ScheduleInterval,
			WorkerAdjustInterval: config.SchedulerConfig.WorkerAdjustInterval,
			MaxTotalWorkers:      config.SchedulerConfig.MaxTotalWorkers,
			MinWorkersPerQueue:   config.SchedulerConfig.MinWorkersPerQueue,
		}
		manager.priorityScheduler = NewPriorityScheduler(manager, schedulerConfig)

		// 应用配置中的队列权重
		if config.SchedulerConfig.QueueWeights != nil {
			// 权重将在调度器启动时应用
			logger.Info("Queue weights configured: %v", config.SchedulerConfig.QueueWeights)
		}
	}

	return manager
}

// Start 启动队列管理器
func (m *Manager) Start(ctx context.Context) error {
	m.running = true
	logger.Info("Queue manager started")

	// 启动默认队列

	for _, queueName := range DefaultQueues {
		if err := m.CreateQueue(ctx, string(queueName)); err != nil {
			logger.Error("Failed to create queue %s: %v", queueName, err)
			return err
		}
	}

	// 启动优先级调度器或传统工作者
	if m.usePriorityScheduler && m.priorityScheduler != nil {
		if err := m.priorityScheduler.Start(ctx); err != nil {
			logger.Error("Failed to start priority scheduler: %v", err)
			return err
		}
		logger.Info("Priority scheduler started")
	} else {
		// 启动传统工作者（向后兼容）
		for queueName := range m.queues {
			if err := m.startTraditionalWorkers(ctx, queueName, m.config.DefaultWorkers); err != nil {
				logger.Error("Failed to start workers for queue %s: %v", queueName, err)
			}
		}
	}

	// 启动监控协程
	go m.monitorQueues(ctx)

	return nil
}

// Stop 停止队列管理器
func (m *Manager) Stop(ctx context.Context) error {
	if !m.running {
		return nil
	}

	m.running = false
	logger.Info("Queue manager stopping...")

	// 停止优先级调度器
	if m.priorityScheduler != nil {
		if err := m.priorityScheduler.Stop(ctx); err != nil {
			logger.Error("Failed to stop priority scheduler: %v", err)
		}
	}

	// 停止传统工作者
	m.workersMutex.Lock()
	for workerID, worker := range m.workers {
		worker.Stop()
		delete(m.workers, workerID)
	}
	m.workersMutex.Unlock()

	close(m.stopChan)
	logger.Info("Queue manager stopped")
	return nil
}

// 获取调度器统计信息
func (m *Manager) GetSchedulerStats(ctx context.Context) (*SchedulerStats, error) {
	if m.priorityScheduler == nil {
		return nil, fmt.Errorf("priority scheduler not enabled")
	}
	return m.priorityScheduler.GetSchedulerStats(ctx)
}

// 调整队列权重
func (m *Manager) AdjustQueueWeight(queueName string, weight int) error {
	if m.priorityScheduler == nil {
		return fmt.Errorf("priority scheduler not enabled")
	}
	return m.priorityScheduler.AdjustQueueWeight(queueName, weight)
}

// 处理紧急消息
func (m *Manager) HandleUrgentMessage(ctx context.Context) {
	if m.priorityScheduler != nil {
		m.priorityScheduler.HandleUrgentMessage(ctx)
	}
}

// CreateQueue 创建队列
func (m *Manager) CreateQueue(ctx context.Context, name string) error {
	m.queuesMutex.Lock()
	defer m.queuesMutex.Unlock()

	if _, exists := m.queues[name]; exists {
		return fmt.Errorf("queue %s already exists", name)
	}

	queue := NewQueue(name, m.redisClient, m.config)
	m.queues[name] = queue

	// 创建工作者池
	workerPool := NewWorkerPool(m.config.DefaultWorkers, queue, m.GetHandler(name))

	// 启动工作者池
	workerPool.Start(ctx)

	return nil
}

// GetQueue 获取队列
func (m *Manager) GetQueue(name string) (*Queue, error) {
	m.queuesMutex.RLock()
	defer m.queuesMutex.RUnlock()

	queue, exists := m.queues[name]
	if !exists {
		return nil, fmt.Errorf("queue %s not found", name)
	}

	return queue, nil
}

// 获取所有队列
func (m *Manager) GetAllQueues() []*Queue {
	m.queuesMutex.RLock()
	defer m.queuesMutex.RUnlock()

	queues := make([]*Queue, 0, len(m.queues))
	for _, queue := range m.queues {
		queues = append(queues, queue)
	}

	return queues
}

// EnqueueMessage 入队消息
func (m *Manager) EnqueueMessage(ctx context.Context, queueName string, message *model.Message) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	return queue.Enqueue(ctx, message)
}

// EnqueueMessageWithPriority 按优先级入队消息
func (m *Manager) EnqueueMessageWithPriority(ctx context.Context, message *model.Message) error {
	var queueName string
	switch message.Priority {
	case model.PriorityUrgent:
		queueName = string(QueueTypeUrgent)
		// 处理紧急消息时提升调度权重
		if m.priorityScheduler != nil {
			go m.priorityScheduler.HandleUrgentMessage(ctx)
		}
	case model.PriorityHigh:
		queueName = string(QueueTypeHigh)
	case model.PriorityMedium:
		queueName = string(QueueTypeMedium)
	case model.PriorityLow:
		queueName = string(QueueTypeLow)
	default:
		queueName = string(QueueTypeNormal)
	}

	return m.EnqueueMessage(ctx, queueName, message)
}

// EnqueueScheduledMessage 入队定时消息
func (m *Manager) EnqueueScheduledMessage(ctx context.Context, message *model.Message, scheduleTime time.Time) error {
	queue, err := m.GetQueue(string(QueueTypeScheduled))
	if err != nil {
		return err
	}

	return queue.EnqueueScheduled(ctx, message, scheduleTime)
}

// DequeueMessage 出队消息
func (m *Manager) DequeueMessage(ctx context.Context, queueName string) (*QueueMessage, error) {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return nil, err
	}

	return queue.Dequeue(ctx)
}

// AckMessage 确认消息处理完成
func (m *Manager) AckMessage(ctx context.Context, queueName string, messageID string) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	return queue.Ack(ctx, messageID)
}

// NackMessage 拒绝消息（重新入队）
func (m *Manager) NackMessage(ctx context.Context, queueName string, messageID string) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	return queue.Nack(ctx, messageID)
}

// RetryMessage 重试消息
func (m *Manager) RetryMessage(ctx context.Context, message *model.Message) error {
	if message.RetryCount >= message.MaxRetries {
		// 超过最大重试次数，移到死信队列
		return m.EnqueueMessage(ctx, "dead_letter_queue", message)
	}

	message.RetryCount++

	// 计算延迟时间（指数退避）
	delay := time.Duration(message.RetryCount) * m.config.RetryDelay
	scheduleTime := time.Now().Add(delay)

	return m.EnqueueScheduledMessage(ctx, message, scheduleTime)
}

// GetQueueStats 获取队列统计信息
func (m *Manager) GetQueueStats(ctx context.Context) (map[string]*QueueStats, error) {
	m.queuesMutex.RLock()
	defer m.queuesMutex.RUnlock()

	stats := make(map[string]*QueueStats)
	for name, queue := range m.queues {
		queueStats, err := queue.GetStats(ctx)
		if err != nil {
			logger.Error("Failed to get stats for queue %s: %v", name, err)
			continue
		}
		stats[name] = queueStats
	}

	return stats, nil
}

// GetWorkerStats 获取工作者统计信息
func (m *Manager) GetWorkerStats() map[string]*WorkerStats {
	m.workersMutex.RLock()
	defer m.workersMutex.RUnlock()

	stats := make(map[string]*WorkerStats)
	for id, worker := range m.workers {
		stats[id] = worker.GetStats()
	}

	return stats
}

// PurgeQueue 清空队列
func (m *Manager) PurgeQueue(ctx context.Context, queueName string) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	return queue.Purge(ctx)
}

// DeleteQueue 删除队列
func (m *Manager) DeleteQueue(ctx context.Context, queueName string) error {
	m.queuesMutex.Lock()
	defer m.queuesMutex.Unlock()

	queue, exists := m.queues[queueName]
	if !exists {
		return fmt.Errorf("queue %s not found", queueName)
	}

	// 停止相关工作者
	m.workersMutex.Lock()
	for id, worker := range m.workers {
		if worker.queue == queue {
			worker.Stop()
			delete(m.workers, id)
		}
	}
	m.workersMutex.Unlock()

	// 清空队列
	if err := queue.Purge(ctx); err != nil {
		logger.Error("Failed to purge queue %s: %v", queueName, err)
	}

	delete(m.queues, queueName)
	logger.Info("Deleted queue: %s", queueName)
	return nil
}

// monitorQueues 监控队列
func (m *Manager) monitorQueues(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.checkQueueHealth(ctx)
		}
	}
}

// checkQueueHealth 检查队列健康状态
func (m *Manager) checkQueueHealth(ctx context.Context) {
	stats, err := m.GetQueueStats(ctx)
	if err != nil {
		logger.Error("Failed to get queue stats: %v", err)
		return
	}

	for queueName, queueStats := range stats {
		// 检查队列长度
		if queueStats.Length > 1000 {
			logger.Warn("Queue %s has high length: %d", queueName, queueStats.Length)
		}

		// 检查处理中的消息数量
		if queueStats.Processing > 100 {
			logger.Warn("Queue %s has many processing messages: %d", queueName, queueStats.Processing)
		}

		// 检查失败消息数量
		if queueStats.Failed > 50 {
			logger.Warn("Queue %s has many failed messages: %d", queueName, queueStats.Failed)
		}
	}
}

// startTraditionalWorkers 启动传统工作者
func (m *Manager) startTraditionalWorkers(ctx context.Context, queueName string, workerCount int) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	// 获取队列的处理器
	handler := m.GetHandler(queueName)

	for i := 0; i < workerCount; i++ {
		workerID := fmt.Sprintf("%s_traditional_worker_%d", queueName, i)
		worker := NewWorker(workerID, queue, handler)

		m.workersMutex.Lock()
		m.workers[workerID] = worker
		m.workersMutex.Unlock()

		go worker.Start(ctx)
	}

	logger.Info("Started %d traditional workers for queue %s", workerCount, queueName)
	return nil
}

// RegisterHandler 注册消息处理器
func (m *Manager) RegisterHandler(queueName string, handler MessageHandler) {
	m.handlersMutex.Lock()
	defer m.handlersMutex.Unlock()

	m.handlers[queueName] = handler
	logger.Info("Registered handler for queue: %s", queueName)
}

// GetHandler 获取队列的消息处理器
func (m *Manager) GetHandler(queueName string) MessageHandler {
	m.handlersMutex.RLock()
	defer m.handlersMutex.RUnlock()

	return m.handlers[queueName]
}

// RegisterHandlers 批量注册处理器
func (m *Manager) RegisterHandlers(handlers map[string]MessageHandler) {
	m.handlersMutex.Lock()
	defer m.handlersMutex.Unlock()

	for queueName, handler := range handlers {
		m.handlers[queueName] = handler
		logger.Info("Registered handler for queue: %s", queueName)
	}
}

// RegisterHandlerFunc 注册函数式处理器
func (m *Manager) RegisterHandlerFunc(queueName string, handlerFunc MessageHandlerFunc) {
	m.RegisterHandler(queueName, handlerFunc)
}

// RegisterHandlerFuncs 批量注册函数式处理器
func (m *Manager) RegisterHandlerFuncs(handlers map[string]MessageHandlerFunc) {
	m.handlersMutex.Lock()
	defer m.handlersMutex.Unlock()

	for queueName, handlerFunc := range handlers {
		m.handlers[queueName] = MessageHandlerFunc(handlerFunc)
		logger.Info("Registered function handler for queue: %s", queueName)
	}
}
