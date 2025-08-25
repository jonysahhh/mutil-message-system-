package queue

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"multi-message-system/internal/logger"

	"github.com/redis/go-redis/v9"
)

// Worker 队列工作者
type Worker struct {
	id       string
	queue    *Queue
	handler  MessageHandler
	running  int32
	stopChan chan struct{}
	stats    *WorkerStats
	mutex    sync.RWMutex
}

// MessageHandler 消息处理器接口
type MessageHandler interface {
	HandleMessage(ctx context.Context, message *QueueMessage) error
}

// MessageHandlerFunc 消息处理器函数类型
type MessageHandlerFunc func(ctx context.Context, message *QueueMessage) error

// HandleMessage 实现MessageHandler接口
func (f MessageHandlerFunc) HandleMessage(ctx context.Context, message *QueueMessage) error {
	return f(ctx, message)
}

// WorkerStats 工作者统计信息
type WorkerStats struct {
	ID              string    `json:"id"`
	QueueName       string    `json:"queue_name"`
	ProcessedCount  int64     `json:"processed_count"`
	SuccessCount    int64     `json:"success_count"`
	FailedCount     int64     `json:"failed_count"`
	LastProcessedAt time.Time `json:"last_processed_at"`
	StartedAt       time.Time `json:"started_at"`
	IsRunning       bool      `json:"is_running"`
}

// NewWorker 创建工作者
func NewWorker(id string, queue *Queue, handler MessageHandler) *Worker {
	return &Worker{
		id:       id,
		queue:    queue,
		handler:  handler,
		stopChan: make(chan struct{}),
		stats: &WorkerStats{
			ID:        id,
			QueueName: queue.name,
			StartedAt: time.Now(),
		},
	}
}

// Start 启动工作者
func (w *Worker) Start(ctx context.Context) {
	if !atomic.CompareAndSwapInt32(&w.running, 0, 1) {
		return // 已经在运行
	}

	w.mutex.Lock()
	w.stats.IsRunning = true
	w.mutex.Unlock()

	defer func() {
		atomic.StoreInt32(&w.running, 0)
		w.mutex.Lock()
		w.stats.IsRunning = false
		w.mutex.Unlock()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		default:
			w.processMessage(ctx)
		}
	}
}

// Stop 停止工作者
func (w *Worker) Stop() {
	if atomic.LoadInt32(&w.running) == 1 {
		close(w.stopChan)
	}
}

// IsRunning 检查工作者是否在运行
func (w *Worker) IsRunning() bool {
	return atomic.LoadInt32(&w.running) == 1
}

// GetStats 获取工作者统计信息
func (w *Worker) GetStats() *WorkerStats {
	w.mutex.RLock()
	defer w.mutex.RUnlock()

	// 返回副本
	stats := *w.stats
	return &stats
}

// processMessage 处理消息
func (w *Worker) processMessage(ctx context.Context) {
	// 从队列获取消息
	message, err := w.queue.Dequeue(ctx)
	if err != nil {
		if err == redis.Nil {
			// 队列为空，短暂休息
			time.Sleep(time.Millisecond * 100)
			return
		}
		time.Sleep(time.Second) // 避免频繁重试
		return
	}

	w.updateStats(func(stats *WorkerStats) {
		stats.ProcessedCount++
		stats.LastProcessedAt = time.Now()
	})

	// 处理消息
	if err := w.handleMessage(ctx, message); err != nil {
		w.updateStats(func(stats *WorkerStats) {
			stats.FailedCount++
		})

		// 拒绝消息（重新入队或进入死信队列）
		if nackErr := w.queue.Nack(ctx, message.ID); nackErr != nil {
			logger.Error("Worker %s failed to nack message %s: %v", w.id, message.ID, nackErr)
		}
	} else {
		w.updateStats(func(stats *WorkerStats) {
			stats.SuccessCount++
		})

		// 确认消息处理完成
		if ackErr := w.queue.Ack(ctx, message.ID); ackErr != nil {
			logger.Error("Worker %s failed to ack message %s: %v", w.id, message.ID, ackErr)
		}
	}
}

// handleMessage 处理消息
func (w *Worker) handleMessage(ctx context.Context, message *QueueMessage) error {
	if w.handler == nil {
		logger.Warn("Worker %s has no message handler", w.id)
		return nil
	}

	// 设置处理超时
	processCtx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	return w.handler.HandleMessage(processCtx, message)
}

// updateStats 更新统计信息
func (w *Worker) updateStats(updateFunc func(*WorkerStats)) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	updateFunc(w.stats)
}

// WorkerPool 工作者池
type WorkerPool struct {
	workers     []*Worker
	workerCount int
	queue       *Queue
	handler     MessageHandler
	running     int32
	stopChan    chan struct{}
}

// NewWorkerPool 创建工作者池
func NewWorkerPool(workerCount int, queue *Queue, handler MessageHandler) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		queue:       queue,
		handler:     handler,
		stopChan:    make(chan struct{}),
	}
}

// Start 启动工作者池
func (p *WorkerPool) Start(ctx context.Context) {
	if !atomic.CompareAndSwapInt32(&p.running, 0, 1) {
		return // 已经在运行
	}

	p.workers = make([]*Worker, p.workerCount)

	for i := 0; i < p.workerCount; i++ {
		workerID := fmt.Sprintf("%s_pool_worker_%d", p.queue.name, i)
		worker := NewWorker(workerID, p.queue, p.handler)
		p.workers[i] = worker

		go worker.Start(ctx)
	}
	// 监控工作者
	go p.monitorWorkers(ctx)
}

// Stop 停止工作者池
func (p *WorkerPool) Stop() {
	if !atomic.CompareAndSwapInt32(&p.running, 1, 0) {
		return // 已经停止
	}

	close(p.stopChan)

	for _, worker := range p.workers {
		worker.Stop()
	}
}

// GetStats 获取工作者池统计信息
func (p *WorkerPool) GetStats() []*WorkerStats {
	var stats []*WorkerStats
	for _, worker := range p.workers {
		stats = append(stats, worker.GetStats())
	}
	return stats
}

// monitorWorkers 监控工作者
func (p *WorkerPool) monitorWorkers(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.stopChan:
			return
		case <-ticker.C:
			p.checkWorkerHealth()
		}
	}
}

// checkWorkerHealth 检查工作者健康状态
func (p *WorkerPool) checkWorkerHealth() {
	for i, worker := range p.workers {
		if !worker.IsRunning() {
			logger.Warn("Worker %s is not running, restarting...", worker.id)

			// 重启工作者
			workerID := fmt.Sprintf("%s_pool_worker_%d", p.queue.name, i)
			newWorker := NewWorker(workerID, p.queue, p.handler)
			p.workers[i] = newWorker

			go newWorker.Start(context.Background())
		}
	}
}
