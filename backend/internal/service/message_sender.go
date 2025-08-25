package service

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/channels"
	"multi-message-system/pkg/queue"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// MessageSenderService 消息发送服务
type MessageSenderService struct {
	channelManager   channels.ChannelManager
	channelFactory   channels.ChannelFactory
	messageProcessor *channels.MessageProcessor
	queueManager     *queue.Manager
	messageRepo      *repository.MessageRepository
	channelRepo      *repository.ChannelRepository
	db               *gorm.DB
	redisClient      *redis.Client
}

// NewMessageSenderService 创建消息发送服务
func NewMessageSenderService(
	db *gorm.DB,
	redisClient *redis.Client,
	messageRepo *repository.MessageRepository,
	channelRepo *repository.ChannelRepository,
) (*MessageSenderService, error) {
	config := config.GetConfig().MessageSender
	// 创建队列管理器 使用系统配置
	queueManager := queue.NewManager(redisClient)

	// 创建渠道工厂
	channelFactory := channels.NewDefaultChannelFactory()

	// 创建渠道管理器
	channelManager := channels.NewDefaultChannelManager(channelFactory)

	// 创建消息处理器
	processorOptions := &channels.ProcessorOptions{
		MaxRetries:      config.MaxRetries,
		RetryDelay:      config.RetryDelay,
		ProcessTimeout:  config.ProcessTimeout,
		EnableFallback:  config.EnableFallback,
		FallbackChannel: config.FallbackChannel,
	}
	// 创建仓库适配器
	repoAdapter := &messageRepositoryAdapter{messageRepo}
	messageProcessor := channels.NewMessageProcessor(channelManager, repoAdapter, processorOptions)

	service := &MessageSenderService{
		channelManager:   channelManager,
		channelFactory:   channelFactory,
		messageProcessor: messageProcessor,
		queueManager:     queueManager,
		messageRepo:      messageRepo,
		channelRepo:      channelRepo,
		db:               db,
		redisClient:      redisClient,
	}

	return service, nil
}

// Start 启动消息发送服务 必须先注册消息处理器，再启动队列
func (s *MessageSenderService) Start(ctx context.Context) error {
	logger.Info("Starting message sender service...")

	// 加载渠道配置
	if err := s.loadChannels(ctx); err != nil {
		return fmt.Errorf("failed to load channels: %w", err)
	}
	// 注册消息处理器

	for _, queueName := range queue.DefaultQueues {
		s.queueManager.RegisterHandler(string(queueName), s.messageProcessor)
	}
	// 启动队列管理器
	if err := s.queueManager.Start(ctx); err != nil {
		return fmt.Errorf("failed to start queue manager: %w", err)
	}
	logger.Info("Message sender service started successfully")
	return nil
}

// Stop 停止消息发送服务
func (s *MessageSenderService) Stop(ctx context.Context) error {
	logger.Info("Stopping message sender service...")

	// 停止队列管理器
	if err := s.queueManager.Stop(ctx); err != nil {
		logger.Error("Failed to stop queue manager: %v", err)
	}

	logger.Info("Message sender service stopped")
	return nil
}

// SendMessage 发送消息（异步）
func (s *MessageSenderService) SendMessage(ctx context.Context, message *model.Message) error {
	// 验证消息
	if err := s.validateMessage(message); err != nil {
		return fmt.Errorf("invalid message: %w", err)
	}

	// 设置默认状态
	if message.Status == "" {
		message.Status = model.MessageStatusPending
	}

	// 添加到队列
	messageQueue, err := s.queueManager.GetQueue(string(message.Priority))
	if err != nil {
		return fmt.Errorf("failed to get message queue: %w", err)
	}

	if message.ScheduledAt != nil && message.ScheduledAt.After(time.Now()) {
		// 定时消息
		if err := messageQueue.EnqueueScheduled(ctx, message, *message.ScheduledAt); err != nil {
			return fmt.Errorf("failed to enqueue scheduled message: %w", err)
		}
		logger.Info("Scheduled message %s for %v", message.ID, *message.ScheduledAt)
	} else {
		// 立即发送
		if err := messageQueue.Enqueue(ctx, message); err != nil {
			return fmt.Errorf("failed to enqueue message: %w", err)
		}
		logger.Info("Enqueued message %s for immediate processing", message.ID)
	}

	return nil
}

// SendMessageSync 发送消息（同步） 同步消息无需入队直接发送
func (s *MessageSenderService) SendMessageSync(ctx context.Context, message *model.Message) error {
	// 验证消息
	if err := s.validateMessage(message); err != nil {
		return fmt.Errorf("invalid message: %w", err)
	}
	now := time.Now()
	queueMessage := &queue.QueueMessage{
		ID:          message.ID,
		Message:     message,
		EnqueueTime: now,
		DequeueTime: now,
		Metadata:    map[string]interface{}{},
	}

	err := s.messageProcessor.HandleMessage(ctx, queueMessage)
	if err != nil || message.Status != model.MessageStatusSuccess {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil

}

// GetChannelManager 获取渠道管理器
func (s *MessageSenderService) GetChannelManager() channels.ChannelManager {
	return s.channelManager
}

// GetQueueManager 获取队列管理器
func (s *MessageSenderService) GetQueueManager() *queue.Manager {
	return s.queueManager
}

// RefreshChannels 刷新渠道配置
func (s *MessageSenderService) RefreshChannels(ctx context.Context) error {
	return s.loadChannels(ctx)
}

// GetServiceStats 获取服务统计信息
func (s *MessageSenderService) GetServiceStats(ctx context.Context) (*ServiceStats, error) {
	// 获取队列统计
	queueStats, err := s.queueManager.GetQueueStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get queue stats: %w", err)
	}

	// 获取渠道统计
	channelStats, err := s.channelManager.GetAllChannelStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel stats: %w", err)
	}

	// 获取处理器统计
	processorStats := s.messageProcessor.GetStats()

	return &ServiceStats{
		QueueStats:     queueStats,
		ChannelStats:   channelStats,
		ProcessorStats: processorStats,
		UpdatedAt:      time.Now(),
	}, nil
}

// loadChannels 加载渠道配置
func (s *MessageSenderService) loadChannels(ctx context.Context) error {
	// 从数据库获取渠道配置
	channels, err := s.channelRepo.GetEnabledChannels(ctx)
	if err != nil {
		return fmt.Errorf("failed to get enabled channels: %w", err)
	}

	// 加载渠道到管理器
	if err := s.channelManager.LoadChannelsFromConfig(channels); err != nil {
		return fmt.Errorf("failed to load channels: %w", err)
	}

	logger.Info("Loaded %d channels", len(channels))
	return nil
}

// validateMessage 验证消息
func (s *MessageSenderService) validateMessage(message *model.Message) error {
	if message.Content == "" {
		return fmt.Errorf("message content is required")
	}

	if message.Recipient == "" {
		return fmt.Errorf("message recipient is required")
	}

	if message.ChannelType == "" {
		return fmt.Errorf("message channel type is required")
	}

	return nil
}

// ServiceStats 服务统计信息
type ServiceStats struct {
	QueueStats     map[string]*queue.QueueStats    `json:"queue_stats"`
	ChannelStats   map[uint]*channels.ChannelStats `json:"channel_stats"`
	ProcessorStats *channels.ProcessorStats        `json:"processor_stats"`
	UpdatedAt      time.Time                       `json:"updated_at"`
}

// messageRepositoryAdapter 消息仓库适配器
type messageRepositoryAdapter struct {
	repo *repository.MessageRepository
}

// UpdateStatus 更新消息状态
func (a *messageRepositoryAdapter) UpdateStatus(ctx context.Context, messageID string, status model.MessageStatus) error {
	return a.repo.UpdateStatus(ctx, messageID, status)
}

// UpdateMessage 更新消息
func (a *messageRepositoryAdapter) UpdateMessage(ctx context.Context, message *model.Message) error {
	return a.repo.Update(ctx, message)
}

// CreateSendRecord 创建发送记录
func (a *messageRepositoryAdapter) CreateSendRecord(ctx context.Context, record *model.SendRecord) error {
	return a.repo.CreateSendRecord(ctx, record)
}
