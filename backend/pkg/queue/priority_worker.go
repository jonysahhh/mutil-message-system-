// priority_worker.go
package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"multi-message-system/internal/logger"

	"github.com/redis/go-redis/v9"
)

// PriorityWorkerPool 优先级工作者池
type PriorityWorkerPool struct {
	scheduler    *PriorityScheduler
	workers      map[string][]*PriorityWorker
	workersMutex sync.RWMutex
	taskChan     chan string
	running      bool
	stopChan     chan struct{}
}

// PriorityWorker 优先级感知的工作者
type PriorityWorker struct {
	id           string
	pool         *PriorityWorkerPool
	currentQueue string
	handler      MessageHandler
	running      bool
	stopChan     chan struct{}
	stats        *WorkerStats
	mutex        sync.RWMutex
}

// NewPriorityWorkerPool 创建优先级工作者池
func NewPriorityWorkerPool(scheduler *PriorityScheduler) *PriorityWorkerPool {
	return &PriorityWorkerPool{
		scheduler: scheduler,
		workers:   make(map[string][]*PriorityWorker),
		taskChan:  make(chan string, 1000),
		stopChan:  make(chan struct{}),
	}
}

// Start 启动工作者池
func (p *PriorityWorkerPool) Start(ctx context.Context) error {
	p.running = true

	// 为每个队列创建初始工作者
	for _, queueWeight := range p.scheduler.queues {
		for i := 0; i < queueWeight.CurrentWorkers; i++ {
			worker := p.createWorker(queueWeight.Name, i)
			p.addWorker(queueWeight.Name, worker)
			go worker.Start(ctx)
		}
	}

	// 启动任务分发循环
	go p.taskDispatchLoop(ctx)

	logger.Info("Priority worker pool started")
	return nil
}

// Stop 停止工作者池
func (p *PriorityWorkerPool) Stop(ctx context.Context) error {
	p.running = false
	close(p.stopChan)

	p.workersMutex.Lock()
	defer p.workersMutex.Unlock()

	// 停止所有工作者
	for queueName, workers := range p.workers {
		for _, worker := range workers {
			worker.Stop(ctx)
		}
		logger.Info("Stopped %d workers for queue %s", len(workers), queueName)
	}

	logger.Info("Priority worker pool stopped")
	return nil
}

// ScheduleTask 调度任务
func (p *PriorityWorkerPool) ScheduleTask(queueName string) {
	if !p.running {
		return
	}

	select {
	case p.taskChan <- queueName:
	default:
		// 任务通道满了，跳过这次调度
		logger.Warn("Task channel full, skipping task for queue %s", queueName)
	}
}

// taskDispatchLoop 任务分发循环
func (p *PriorityWorkerPool) taskDispatchLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.stopChan:
			return
		case queueName := <-p.taskChan:
			p.dispatchTask(ctx, queueName)
		}
	}
}

// dispatchTask 分发任务给可用的工作者
func (p *PriorityWorkerPool) dispatchTask(ctx context.Context, queueName string) {
	p.workersMutex.RLock()
	workers, exists := p.workers[queueName]
	p.workersMutex.RUnlock()

	if !exists || len(workers) == 0 {
		return
	}

	// 找到一个空闲的工作者
	for _, worker := range workers {
		if worker.isIdle() {
			worker.assignQueue(queueName)
			return
		}
	}

	// 如果没有空闲工作者，选择第一个（它会在完成当前任务后处理新任务）
	if len(workers) > 0 {
		workers[0].assignQueue(queueName)
	}
}

// AdjustWorkers 调整工作者数量
func (p *PriorityWorkerPool) AdjustWorkers(queueName string, targetCount int) {
	p.workersMutex.Lock()
	defer p.workersMutex.Unlock()

	currentWorkers, exists := p.workers[queueName]
	if !exists {
		currentWorkers = []*PriorityWorker{}
		p.workers[queueName] = currentWorkers
	}

	currentCount := len(currentWorkers)

	if targetCount > currentCount {
		// 增加工作者
		for i := currentCount; i < targetCount; i++ {
			worker := p.createWorker(queueName, i)
			p.workers[queueName] = append(p.workers[queueName], worker)
			go worker.Start(context.Background())
		}
		logger.Debug("Added %d workers for queue %s", targetCount-currentCount, queueName)
	} else if targetCount < currentCount {
		// 减少工作者
		workersToStop := currentWorkers[targetCount:]
		p.workers[queueName] = currentWorkers[:targetCount]

		for _, worker := range workersToStop {
			go worker.Stop(context.Background())
		}
		logger.Debug("Removed %d workers for queue %s", currentCount-targetCount, queueName)
	}
}

// createWorker 创建工作者
func (p *PriorityWorkerPool) createWorker(queueName string, index int) *PriorityWorker {
	workerID := fmt.Sprintf("%s_priority_worker_%d", queueName, index)

	// 获取队列的处理器，如果没有则使用默认处理器
	handler := p.scheduler.manager.GetHandler(queueName)
	if handler == nil {
		handler = &DefaultMessageHandler{}
	}

	return &PriorityWorker{
		id:       workerID,
		pool:     p,
		handler:  handler,
		stopChan: make(chan struct{}),
		stats: &WorkerStats{
			ID:        workerID,
			QueueName: queueName,
			StartedAt: time.Now(),
		},
	}
}

// addWorker 添加工作者到池中
func (p *PriorityWorkerPool) addWorker(queueName string, worker *PriorityWorker) {
	p.workersMutex.Lock()
	defer p.workersMutex.Unlock()

	if _, exists := p.workers[queueName]; !exists {
		p.workers[queueName] = []*PriorityWorker{}
	}

	p.workers[queueName] = append(p.workers[queueName], worker)
}

// Start 启动优先级工作者
func (w *PriorityWorker) Start(ctx context.Context) {
	w.mutex.Lock()
	w.running = true
	w.stats.IsRunning = true
	w.mutex.Unlock()

	logger.Debug("Priority worker %s started", w.id)

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		default:
			w.processNextMessage(ctx)
		}
	}
}

// Stop 停止优先级工作者
func (w *PriorityWorker) Stop(ctx context.Context) {
	w.mutex.Lock()
	if !w.running {
		w.mutex.Unlock()
		return
	}
	w.running = false
	w.stats.IsRunning = false
	w.mutex.Unlock()

	close(w.stopChan)
	logger.Debug("Priority worker %s stopped", w.id)
}

// processNextMessage 处理下一条消息
func (w *PriorityWorker) processNextMessage(ctx context.Context) {
	// 从调度器获取下一个要处理的队列
	queueName := w.pool.scheduler.GetNextQueue()
	if queueName == "" {
		time.Sleep(100 * time.Millisecond)
		return
	}

	// 获取队列
	queue, err := w.pool.scheduler.manager.GetQueue(queueName)
	if err != nil {
		logger.Error("Failed to get queue %s: %v", queueName, err)
		time.Sleep(100 * time.Millisecond)
		return
	}

	// 尝试获取消息
	message, err := queue.Dequeue(ctx)
	if err != nil {
		if err == redis.Nil {
			// 队列为空，短暂休息
			time.Sleep(100 * time.Millisecond)
			return
		}
		logger.Error("Failed to dequeue message: %v", err)
		return
	}

	// 更新当前处理的队列
	w.mutex.Lock()
	w.currentQueue = queueName
	w.mutex.Unlock()

	// 处理消息
	w.handleMessage(ctx, queue, message)
}

// handleMessage 处理消息
func (w *PriorityWorker) handleMessage(ctx context.Context, queue *Queue, message *QueueMessage) {
	startTime := time.Now()

	w.mutex.Lock()
	w.stats.ProcessedCount++
	w.stats.LastProcessedAt = startTime
	w.mutex.Unlock()

	logger.Debug("Worker %s processing message %s from queue %s",
		w.id, message.ID, queue.name)

	// 处理消息
	err := w.handler.HandleMessage(ctx, message)

	processingTime := time.Since(startTime)

	if err != nil {
		// 处理失败
		w.mutex.Lock()
		w.stats.FailedCount++
		w.mutex.Unlock()

		logger.Error("Worker %s failed to process message %s: %v", w.id, message.ID, err)

		// NACK消息，重新入队
		if nackErr := queue.Nack(ctx, message.ID); nackErr != nil {
			logger.Error("Failed to nack message %s: %v", message.ID, nackErr)
		}
	} else {
		// 处理成功
		w.mutex.Lock()
		w.stats.SuccessCount++
		w.mutex.Unlock()

		logger.Debug("Worker %s successfully processed message %s in %v",
			w.id, message.ID, processingTime)

		// ACK消息
		if ackErr := queue.Ack(ctx, message.ID); ackErr != nil {
			logger.Error("Failed to ack message %s: %v", message.ID, ackErr)
		}
	}

	// 清除当前队列
	w.mutex.Lock()
	w.currentQueue = ""
	w.mutex.Unlock()
}

// isIdle 检查工作者是否空闲
func (w *PriorityWorker) isIdle() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.currentQueue == ""
}

// assignQueue 分配队列给工作者
func (w *PriorityWorker) assignQueue(queueName string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	// TODO  这里只是标记，实际的队列选择在processNextMessage中进行
}

// GetStats 获取工作者统计信息
func (w *PriorityWorker) GetStats() *WorkerStats {
	w.mutex.RLock()
	defer w.mutex.RUnlock()

	// 创建副本避免并发问题
	stats := *w.stats
	return &stats
}

// DefaultMessageHandler 默认消息处理器
type DefaultMessageHandler struct{}

// HandleMessage 处理消息
func (h *DefaultMessageHandler) HandleMessage(ctx context.Context, message *QueueMessage) error {
	// 默认处理逻辑：记录日志
	logger.Info("Processing message: ID=%s, Priority=%s, Content=%s",
		message.ID, message.Message.Priority, message.Message.Content)

	// 模拟处理时间
	time.Sleep(10 * time.Millisecond)

	return nil
}
