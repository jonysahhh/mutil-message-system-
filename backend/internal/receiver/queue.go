package receiver

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/redis/go-redis/v9"
)

// QueueReceiver 消息队列接收器
type QueueReceiver struct {
	messageService *service.MessageService
	queueService   *service.QueueService
	redisClient    *redis.Client
	streamName     string
	consumerGroup  string
	consumerName   string
	running        bool
	stopChan       chan struct{}
}

// NewQueueReceiver 创建队列接收器
func NewQueueReceiver(
	messageService *service.MessageService,
	queueService *service.QueueService,
	redisClient *redis.Client,
) *QueueReceiver {
	return &QueueReceiver{
		messageService: messageService,
		queueService:   queueService,
		redisClient:    redisClient,
		streamName:     "message_input_stream",
		consumerGroup:  "message_receivers",
		consumerName:   fmt.Sprintf("receiver_%d", time.Now().Unix()),
		stopChan:       make(chan struct{}),
	}
}

// Start 启动队列接收器
func (r *QueueReceiver) Start(ctx context.Context) error {
	// 创建消费者组（如果不存在）
	err := r.redisClient.XGroupCreateMkStream(ctx, r.streamName, r.consumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("failed to create consumer group: %w", err)
	}

	r.running = true
	logger.Info("Queue receiver started, stream: %s, group: %s, consumer: %s",
		r.streamName, r.consumerGroup, r.consumerName)

	go r.consumeMessages(ctx)
	return nil
}

// Stop 停止队列接收器
func (r *QueueReceiver) Stop() {
	if r.running {
		r.running = false
		close(r.stopChan)
		logger.Info("Queue receiver stopped")
	}
}

// consumeMessages 消费消息
func (r *QueueReceiver) consumeMessages(ctx context.Context) {
	for r.running {
		select {
		case <-r.stopChan:
			return
		case <-ctx.Done():
			return
		default:
			r.processMessages(ctx)
		}
	}
}

// processMessages 处理消息
func (r *QueueReceiver) processMessages(ctx context.Context) {
	// 读取消息
	streams, err := r.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    r.consumerGroup,
		Consumer: r.consumerName,
		Streams:  []string{r.streamName, ">"},
		Count:    10,
		Block:    time.Second * 5,
	}).Result()

	if err != nil {
		if err != redis.Nil {
			logger.Error("Failed to read from stream: %v", err)
		}
		return
	}

	for _, stream := range streams {
		for _, message := range stream.Messages {
			r.handleStreamMessage(ctx, message)
		}
	}
}

// handleStreamMessage 处理流消息
func (r *QueueReceiver) handleStreamMessage(ctx context.Context, streamMsg redis.XMessage) {
	defer func() {
		// 确认消息处理完成
		r.redisClient.XAck(ctx, r.streamName, r.consumerGroup, streamMsg.ID)
	}()

	// 解析消息内容
	messageData, exists := streamMsg.Values["message"]
	if !exists {
		logger.Error("Message data not found in stream message: %s", streamMsg.ID)
		return
	}

	var req model.MessageRequest
	if err := json.Unmarshal([]byte(messageData.(string)), &req); err != nil {
		logger.Error("Failed to unmarshal message request: %v", err)
		return
	}

	// 创建消息
	message := &model.Message{
		Title:       req.Title,
		Content:     req.Content,
		ContentType: req.ContentType,
		Recipient:   req.Recipient,
		ChannelType: req.ChannelType,
		ChannelID:   req.ChannelID,
		TemplateID:  req.TemplateID,
		Source:      req.Source,
		Priority:    req.Priority,
		ScheduledAt: req.ScheduledAt,
		Metadata:    req.Metadata,
		RequestID:   streamMsg.ID,
		APIVersion:  "v1",
	}

	// 设置默认值
	if message.ContentType == "" {
		message.ContentType = model.ContentTypeText
	}
	if message.Priority == "" {
		message.Priority = model.PriorityMedium
	}
	if message.Source == "" {
		message.Source = "queue"
	}

	// 预处理消息
	httpReceiver := &HTTPReceiver{
		messageService: r.messageService,
		queueService:   r.queueService,
	}
	if err := httpReceiver.preprocessMessage(ctx, message, req.Variables); err != nil {
		logger.Error("Failed to preprocess queue message: %v", err)
		return
	}

	// 保存消息
	if err := r.messageService.CreateMessage(ctx, message); err != nil {
		logger.Error("Failed to create queue message: %v", err)
		return
	}

	// 加入处理队列
	if err := r.queueService.EnqueueMessage(ctx, message); err != nil {
		logger.Error("Failed to enqueue message from queue: %v", err)
		message.MarkAsFailed("Failed to enqueue message")
		r.messageService.UpdateMessage(ctx, message)
		return
	}

	logger.Info("Queue message processed successfully: %d", message.ID)
}

// SendMessage 向队列发送消息（用于外部系统）
func (r *QueueReceiver) SendMessage(ctx context.Context, req model.MessageRequest) error {
	messageData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal message request: %w", err)
	}

	_, err = r.redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: r.streamName,
		Values: map[string]interface{}{
			"message":   string(messageData),
			"timestamp": time.Now().Unix(),
			"source":    "external",
		},
	}).Result()

	if err != nil {
		return fmt.Errorf("failed to add message to stream: %w", err)
	}

	return nil
}

// GetPendingMessages 获取待处理消息数量
func (r *QueueReceiver) GetPendingMessages(ctx context.Context) (int64, error) {
	info, err := r.redisClient.XInfoGroups(ctx, r.streamName).Result()
	if err != nil {
		return 0, err
	}

	for _, group := range info {
		if group.Name == r.consumerGroup {
			return group.Pending, nil
		}
	}

	return 0, nil
}

// GetStreamInfo 获取流信息
func (r *QueueReceiver) GetStreamInfo(ctx context.Context) (*StreamInfo, error) {
	info, err := r.redisClient.XInfoStream(ctx, r.streamName).Result()
	if err != nil {
		return nil, err
	}

	groupInfo, err := r.redisClient.XInfoGroups(ctx, r.streamName).Result()
	if err != nil {
		return nil, err
	}

	var consumerGroups []ConsumerGroupInfo
	for _, group := range groupInfo {
		consumerGroups = append(consumerGroups, ConsumerGroupInfo{
			Name:            group.Name,
			Consumers:       group.Consumers,
			Pending:         group.Pending,
			LastDeliveredID: group.LastDeliveredID,
		})
	}

	return &StreamInfo{
		Name:            r.streamName,
		Length:          info.Length,
		RadixTreeKeys:   info.RadixTreeKeys,
		RadixTreeNodes:  info.RadixTreeNodes,
		Groups:          consumerGroups,
		LastGeneratedID: info.LastGeneratedID,
		FirstEntry:      info.FirstEntry,
		LastEntry:       info.LastEntry,
	}, nil
}

// StreamInfo 流信息
type StreamInfo struct {
	Name            string              `json:"name"`
	Length          int64               `json:"length"`
	RadixTreeKeys   int64               `json:"radix_tree_keys"`
	RadixTreeNodes  int64               `json:"radix_tree_nodes"`
	Groups          []ConsumerGroupInfo `json:"groups"`
	LastGeneratedID string              `json:"last_generated_id"`
	FirstEntry      redis.XMessage      `json:"first_entry"`
	LastEntry       redis.XMessage      `json:"last_entry"`
}

// ConsumerGroupInfo 消费者组信息
type ConsumerGroupInfo struct {
	Name            string `json:"name"`
	Consumers       int64  `json:"consumers"`
	Pending         int64  `json:"pending"`
	LastDeliveredID string `json:"last_delivered_id"`
}
