package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"github.com/redis/go-redis/v9"
)

// Queue 队列实现
type Queue struct {
	name        string
	redisClient *redis.Client
	config      *config.QueueConfig
}

// QueueMessage 队列消息
type QueueMessage struct {
	ID          string                 `json:"id"`
	Message     *model.Message         `json:"message"`
	EnqueueTime time.Time              `json:"enqueue_time"`
	DequeueTime time.Time              `json:"dequeue_time"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// NewQueue 创建队列
func NewQueue(name string, redisClient *redis.Client, config *config.QueueConfig) *Queue {
	return &Queue{
		name:        name,
		redisClient: redisClient,
		config:      config,
	}
}

func (q *Queue) GetName() string {
	return q.name
}

// Enqueue 入队消息
func (q *Queue) Enqueue(ctx context.Context, message *model.Message) error {
	queueMsg := &QueueMessage{
		ID:          message.ID,
		Message:     message,
		EnqueueTime: time.Now(),
		Metadata:    map[string]interface{}{},
	}

	data, err := json.Marshal(queueMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal queue message: %w", err)
	}

	// 检查队列长度
	length, err := q.redisClient.LLen(ctx, q.getQueueKey()).Result()
	if err != nil {
		return fmt.Errorf("failed to get queue length: %w", err)
	}

	if length >= int64(q.config.MaxLength) {
		return fmt.Errorf("queue %s is full (length: %d)", q.name, length)
	}

	// 添加到队列
	err = q.redisClient.LPush(ctx, q.getQueueKey(), data).Err()
	if err != nil {
		return fmt.Errorf("failed to enqueue message: %w", err)
	}

	logger.Debug("Enqueued message %s to queue %s", queueMsg.ID, q.name)
	return nil
}

// EnqueueScheduled 入队定时消息
func (q *Queue) EnqueueScheduled(ctx context.Context, message *model.Message, scheduleTime time.Time) error {
	queueMsg := &QueueMessage{
		ID:          message.ID,
		Message:     message,
		EnqueueTime: time.Now(),
		Metadata: map[string]interface{}{
			"scheduled_time": scheduleTime.Unix(),
		},
	}

	data, err := json.Marshal(queueMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal scheduled message: %w", err)
	}

	// 添加到延迟队列（使用sorted set）
	score := float64(scheduleTime.Unix())
	err = q.redisClient.ZAdd(ctx, q.getScheduledKey(), redis.Z{
		Score:  score,
		Member: string(data),
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to enqueue scheduled message: %w", err)
	}

	logger.Debug("Enqueued scheduled message %s to queue %s at %v", queueMsg.ID, q.name, scheduleTime)
	return nil
}

// Dequeue 出队消息
func (q *Queue) Dequeue(ctx context.Context) (*QueueMessage, error) {
	// 首先检查是否有超时消息
	if err := q.processScheduledMessages(ctx); err != nil {
		logger.Error("Failed to process scheduled messages: %v", err)
	}

	// 从队列中获取消息
	result, err := q.redisClient.BRPop(ctx, time.Second*5, q.getQueueKey()).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, redis.Nil // 队列为空
		}
		return nil, fmt.Errorf("failed to dequeue message: %w", err)
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid dequeue result")
	}

	var queueMsg QueueMessage
	if err := json.Unmarshal([]byte(result[1]), &queueMsg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal queue message: %w", err)
	}

	queueMsg.DequeueTime = time.Now()

	// 添加到处理中队列
	if err := q.addToProcessing(ctx, &queueMsg); err != nil {
		logger.Error("Failed to add message to processing queue: %v", err)
	}

	logger.Debug("Dequeued message %s from queue %s", queueMsg.ID, q.name)
	return &queueMsg, nil
}

// Ack 确认消息处理完成
func (q *Queue) Ack(ctx context.Context, messageID string) error {
	// 从处理中队列移除
	err := q.redisClient.HDel(ctx, q.getProcessingKey(), messageID).Err()
	if err != nil {
		return fmt.Errorf("failed to ack message: %w", err)
	}

	logger.Debug("Acked message %s in queue %s", messageID, q.name)
	return nil
}

// Nack 拒绝消息（重新入队）
func (q *Queue) Nack(ctx context.Context, messageID string) error {
	// 从处理中队列获取消息
	data, err := q.redisClient.HGet(ctx, q.getProcessingKey(), messageID).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("message %s not found in processing queue", messageID)
		}
		return fmt.Errorf("failed to get processing message: %w", err)
	}

	var queueMsg QueueMessage
	if err := json.Unmarshal([]byte(data), &queueMsg); err != nil {
		return fmt.Errorf("failed to unmarshal processing message: %w", err)
	}

	// 增加重试次数
	queueMsg.Message.RetryCount++

	// 重新入队
	if err := q.Enqueue(ctx, queueMsg.Message); err != nil {
		return fmt.Errorf("failed to requeue message: %w", err)
	}

	// 从处理中队列移除
	if err := q.redisClient.HDel(ctx, q.getProcessingKey(), messageID).Err(); err != nil {
		logger.Error("Failed to remove message from processing queue: %v", err)
	}

	logger.Debug("Nacked and requeued message %s in queue %s", messageID, q.name)
	return nil
}

// GetStats 获取队列统计信息
func (q *Queue) GetStats(ctx context.Context) (*QueueStats, error) {
	// 队列长度
	length, err := q.redisClient.LLen(ctx, q.getQueueKey()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get queue length: %w", err)
	}

	// 处理中消息数量
	processing, err := q.redisClient.HLen(ctx, q.getProcessingKey()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get processing count: %w", err)
	}

	// 定时消息数量
	scheduled, err := q.redisClient.ZCard(ctx, q.getScheduledKey()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get scheduled count: %w", err)
	}

	// 失败消息数量（这里简化处理，实际可能需要单独的失败队列）
	failed := int64(0)

	return &QueueStats{
		Name:       q.name,
		Length:     length,
		Processing: processing,
		Scheduled:  scheduled,
		Failed:     failed,
		UpdatedAt:  time.Now(),
	}, nil
}

// Purge 清空队列
func (q *Queue) Purge(ctx context.Context) error {
	pipe := q.redisClient.Pipeline()
	pipe.Del(ctx, q.getQueueKey())
	pipe.Del(ctx, q.getProcessingKey())
	pipe.Del(ctx, q.getScheduledKey())

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to purge queue: %w", err)
	}

	logger.Info("Purged queue: %s", q.name)
	return nil
}

// processScheduledMessages 处理定时消息
func (q *Queue) processScheduledMessages(ctx context.Context) error {
	now := float64(time.Now().Unix())

	// 获取到期的定时消息
	messages, err := q.redisClient.ZRangeByScore(ctx, q.getScheduledKey(), &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil {
		if err == redis.Nil {
			return nil
		}
		return fmt.Errorf("failed to get scheduled messages: %w", err)
	}

	for _, msgData := range messages {
		var queueMsg QueueMessage
		if err := json.Unmarshal([]byte(msgData), &queueMsg); err != nil {
			logger.Error("Failed to unmarshal scheduled message: %v", err)
			continue
		}

		// 移动到主队列
		if err := q.Enqueue(ctx, queueMsg.Message); err != nil {
			logger.Error("Failed to enqueue scheduled message: %v", err)
			continue
		}

		// 从定时队列移除
		if err := q.redisClient.ZRem(ctx, q.getScheduledKey(), msgData).Err(); err != nil {
			logger.Error("Failed to remove scheduled message: %v", err)
		}

		logger.Debug("Moved scheduled message %s to main queue %s", queueMsg.ID, q.name)
	}

	return nil
}

// addToProcessing 添加到处理中队列
func (q *Queue) addToProcessing(ctx context.Context, queueMsg *QueueMessage) error {
	data, err := json.Marshal(queueMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal processing message: %w", err)
	}

	err = q.redisClient.HSet(ctx, q.getProcessingKey(), queueMsg.ID, data).Err()
	if err != nil {
		return fmt.Errorf("failed to add to processing queue: %w", err)
	}

	// 设置过期时间
	if q.config.VisibilityTimeout > 0 {
		q.redisClient.Expire(ctx, q.getProcessingKey(), q.config.VisibilityTimeout)
	}

	return nil
}

// getQueueKey 获取队列键名
func (q *Queue) getQueueKey() string {
	return fmt.Sprintf("queue:%s", q.name)
}

// getProcessingKey 获取处理中队列键名
func (q *Queue) getProcessingKey() string {
	return fmt.Sprintf("queue:%s:processing", q.name)
}

// getScheduledKey 获取定时队列键名
func (q *Queue) getScheduledKey() string {
	return fmt.Sprintf("queue:%s:scheduled", q.name)
}

// QueueStats 队列统计信息
type QueueStats struct {
	Name       string    `json:"name"`
	Length     int64     `json:"length"`
	Processing int64     `json:"processing"`
	Scheduled  int64     `json:"scheduled"`
	Failed     int64     `json:"failed"`
	UpdatedAt  time.Time `json:"updated_at"`
}
