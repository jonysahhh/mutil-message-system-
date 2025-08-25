package service

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/queue"

	"github.com/redis/go-redis/v9"
)

// QueueService 队列服务
type QueueService struct {
	manager     *queue.Manager
	redisClient *redis.Client
}

// NewQueueService 创建队列服务
func NewQueueService(redisClient *redis.Client) *QueueService {
	manager := queue.NewManager(redisClient)

	return &QueueService{
		manager:     manager,
		redisClient: redisClient,
	}
}

// Start 启动队列服务
func (s *QueueService) Start(ctx context.Context) error {
	return s.manager.Start(ctx)
}

// Stop 停止队列服务
func (s *QueueService) Stop(ctx context.Context) error {
	return s.manager.Stop(ctx)
}

// EnqueueMessage 入队消息
func (s *QueueService) EnqueueMessage(ctx context.Context, message *model.Message) error {
	// 根据消息优先级选择队列
	return s.manager.EnqueueMessageWithPriority(ctx, message)
}

// EnqueueScheduledMessage 入队定时消息
func (s *QueueService) EnqueueScheduledMessage(ctx context.Context, message *model.Message, scheduleTime time.Time) error {
	return s.manager.EnqueueScheduledMessage(ctx, message, scheduleTime)
}

// EnqueueToQueue 入队到指定队列
func (s *QueueService) EnqueueToQueue(ctx context.Context, queueName string, message *model.Message) error {
	return s.manager.EnqueueMessage(ctx, queueName, message)
}

// DequeueMessage 出队消息
func (s *QueueService) DequeueMessage(ctx context.Context, queueName string) (*queue.QueueMessage, error) {
	return s.manager.DequeueMessage(ctx, queueName)
}

// AckMessage 确认消息处理完成
func (s *QueueService) AckMessage(ctx context.Context, queueName string, messageID string) error {
	return s.manager.AckMessage(ctx, queueName, messageID)
}

// NackMessage 拒绝消息
func (s *QueueService) NackMessage(ctx context.Context, queueName string, messageID string) error {
	return s.manager.NackMessage(ctx, queueName, messageID)
}

// RetryMessage 重试消息
func (s *QueueService) RetryMessage(ctx context.Context, message *model.Message) error {
	return s.manager.RetryMessage(ctx, message)
}

// GetQueueStats 获取队列统计信息
func (s *QueueService) GetQueueStats(ctx context.Context) (map[string]*queue.QueueStats, error) {
	return s.manager.GetQueueStats(ctx)
}

// GetWorkerStats 获取工作者统计信息
func (s *QueueService) GetWorkerStats() map[string]*queue.WorkerStats {
	return s.manager.GetWorkerStats()
}

// CreateQueue 创建队列
func (s *QueueService) CreateQueue(ctx context.Context, name string) error {
	return s.manager.CreateQueue(ctx, name)
}

// DeleteQueue 删除队列
func (s *QueueService) DeleteQueue(ctx context.Context, queueName string) error {
	return s.manager.DeleteQueue(ctx, queueName)
}

// PurgeQueue 清空队列
func (s *QueueService) PurgeQueue(ctx context.Context, queueName string) error {
	return s.manager.PurgeQueue(ctx, queueName)
}

// GetQueueInfo 获取队列信息
func (s *QueueService) GetQueueInfo(ctx context.Context, queueName string) (*QueueInfo, error) {
	queue, err := s.manager.GetQueue(queueName)
	if err != nil {
		return nil, err
	}

	stats, err := queue.GetStats(ctx)
	if err != nil {
		return nil, err
	}

	return &QueueInfo{
		Name:      queueName,
		Stats:     stats,
		CreatedAt: time.Now(), // 这里应该从配置或数据库获取实际创建时间
		UpdatedAt: stats.UpdatedAt,
	}, nil
}

// GetAllQueues 获取所有队列信息
func (s *QueueService) GetAllQueues(ctx context.Context) ([]*QueueInfo, error) {
	stats, err := s.manager.GetQueueStats(ctx)
	if err != nil {
		return nil, err
	}

	var queues []*QueueInfo
	for name, queueStats := range stats {
		queues = append(queues, &QueueInfo{
			Name:      name,
			Stats:     queueStats,
			CreatedAt: time.Now(), // 这里应该从配置或数据库获取实际创建时间
			UpdatedAt: queueStats.UpdatedAt,
		})
	}

	return queues, nil
}

// ProcessMessage 处理消息（用于工作者）
func (s *QueueService) ProcessMessage(ctx context.Context, queueMsg *queue.QueueMessage, processor MessageProcessor) error {
	if processor == nil {
		return fmt.Errorf("message processor is nil")
	}

	logger.Debug("Processing message %s from queue", queueMsg.ID)

	// 处理消息
	if err := processor.Process(ctx, queueMsg.Message); err != nil {
		logger.Error("Failed to process message %s: %v", queueMsg.ID, err)
		return err
	}

	logger.Debug("Successfully processed message %s", queueMsg.ID)
	return nil
}

// RegisterMessageHandler 注册消息处理器
func (s *QueueService) RegisterMessageHandler(queueName string, handler queue.MessageHandler) error {
	// 这里可以实现消息处理器的注册逻辑
	// 实际实现中可能需要更复杂的处理器管理
	logger.Info("Registered message handler for queue: %s", queueName)
	return nil
}

// GetQueueHealth 获取队列健康状态
func (s *QueueService) GetQueueHealth(ctx context.Context) (*QueueHealth, error) {
	stats, err := s.manager.GetQueueStats(ctx)
	if err != nil {
		return nil, err
	}

	workerStats := s.manager.GetWorkerStats()

	health := &QueueHealth{
		Status:       "healthy",
		TotalQueues:  len(stats),
		TotalWorkers: len(workerStats),
		CheckedAt:    time.Now(),
		Queues:       make(map[string]*QueueHealthInfo),
	}

	// 检查每个队列的健康状态
	for name, queueStats := range stats {
		queueHealth := &QueueHealthInfo{
			Name:       name,
			Status:     "healthy",
			Length:     queueStats.Length,
			Processing: queueStats.Processing,
			Scheduled:  queueStats.Scheduled,
			Failed:     queueStats.Failed,
		}

		// 检查队列是否有问题
		if queueStats.Length > 1000 {
			queueHealth.Status = "warning"
			queueHealth.Issues = append(queueHealth.Issues, "High queue length")
		}

		if queueStats.Processing > 100 {
			queueHealth.Status = "warning"
			queueHealth.Issues = append(queueHealth.Issues, "Many processing messages")
		}

		if queueStats.Failed > 50 {
			queueHealth.Status = "error"
			queueHealth.Issues = append(queueHealth.Issues, "Many failed messages")
		}

		health.Queues[name] = queueHealth

		// 更新整体健康状态
		if queueHealth.Status == "error" {
			health.Status = "error"
		} else if queueHealth.Status == "warning" && health.Status == "healthy" {
			health.Status = "warning"
		}
	}

	return health, nil
}

// GetAllQueueStats 获取所有队列统计信息
func (s *QueueService) GetAllQueueStats(ctx context.Context) (map[string]*queue.QueueStats, error) {
	return s.manager.GetQueueStats(ctx)
}

// MessageProcessor 消息处理器接口
type MessageProcessor interface {
	Process(ctx context.Context, message *model.Message) error
}

// MessageProcessorFunc 消息处理器函数类型
type MessageProcessorFunc func(ctx context.Context, message *model.Message) error

// Process 实现MessageProcessor接口
func (f MessageProcessorFunc) Process(ctx context.Context, message *model.Message) error {
	return f(ctx, message)
}

// QueueInfo 队列信息
type QueueInfo struct {
	Name      string            `json:"name"`
	Stats     *queue.QueueStats `json:"stats"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// QueueHealth 队列健康状态
type QueueHealth struct {
	Status       string                      `json:"status"`
	TotalQueues  int                         `json:"total_queues"`
	TotalWorkers int                         `json:"total_workers"`
	CheckedAt    time.Time                   `json:"checked_at"`
	Queues       map[string]*QueueHealthInfo `json:"queues"`
}

// QueueHealthInfo 队列健康信息
type QueueHealthInfo struct {
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	Length     int64    `json:"length"`
	Processing int64    `json:"processing"`
	Scheduled  int64    `json:"scheduled"`
	Failed     int64    `json:"failed"`
	Issues     []string `json:"issues,omitempty"`
}
