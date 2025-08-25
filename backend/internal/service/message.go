package service

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/snowflake"
	"multi-message-system/pkg/utils"

	"gorm.io/gorm"
)

// MessageService 消息服务
type MessageService struct {
	messageRepo *repository.MessageRepository
	db          *gorm.DB
}

// NewMessageService 创建消息服务
func NewMessageService(messageRepo *repository.MessageRepository, db *gorm.DB) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		db:          db,
	}
}

// 获取发送记录
func (s *MessageService) GetSendRecords(ctx context.Context, messageID string) ([]*model.SendRecord, error) {
	return s.messageRepo.GetSendRecords(ctx, messageID)
}

// CreateMessage 创建消息
func (s *MessageService) CreateMessage(ctx context.Context, message *model.Message) error {
	// 验证消息数据
	if err := s.validateMessage(message); err != nil {
		return err
	}

	// 生成消息ID
	if message.ID == "" {
		message.ID = s.generateMessageID()
	}

	// 设置默认状态
	if message.Status == "" {
		message.Status = model.MessageStatusPending
	}

	// 创建消息
	if err := s.messageRepo.Create(ctx, message); err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	logger.Info("Created message: %s", message.ID)
	return nil
}

// GetMessage 获取消息
func (s *MessageService) GetMessage(ctx context.Context, id string) (*model.Message, error) {
	message, err := s.messageRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}
	return message, nil
}

// UpdateMessage 更新消息
func (s *MessageService) UpdateMessage(ctx context.Context, message *model.Message) error {
	// 验证消息数据
	if err := s.validateMessage(message); err != nil {
		return err
	}

	// 更新消息
	if err := s.messageRepo.Update(ctx, message); err != nil {
		return fmt.Errorf("failed to update message: %w", err)
	}

	logger.Info("Updated message: %d", message.ID)
	return nil
}

// UpdateMessageStatus 更新消息状态
func (s *MessageService) UpdateMessageStatus(ctx context.Context, id string, status model.MessageStatus) error {
	if err := s.messageRepo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("failed to update message status: %w", err)
	}

	logger.Debug("Updated message status: %d -> %s", id, status)
	return nil
}

// GetMessages 获取消息列表
func (s *MessageService) GetMessages(ctx context.Context, filter *MessageFilter) ([]*model.Message, int64, error) {
	if filter == nil {
		filter = &MessageFilter{Page: 1, Size: 10}
	}

	// 计算偏移量
	offset := (filter.Page - 1) * filter.Size

	// 构建过滤条件
	filters := make(map[string]interface{})
	if filter.Status != "" {
		filters["status"] = filter.Status
	}
	if filter.Channel != "" {
		filters["channel_type"] = filter.Channel
	}
	if filter.Source != "" {
		filters["source"] = filter.Source
	}
	if filter.Recipient != "" {
		filters["recipient"] = filter.Recipient
	}
	if !filter.StartTime.IsZero() {
		filters["start_time"] = filter.StartTime
	}
	if !filter.EndTime.IsZero() {
		filters["end_time"] = filter.EndTime
	}

	messages, total, err := s.messageRepo.List(ctx, offset, filter.Size, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get messages: %w", err)
	}

	return messages, total, nil
}

// GetPendingMessages 获取待处理消息
func (s *MessageService) GetPendingMessages(ctx context.Context, limit int) ([]*model.Message, error) {
	messages, err := s.messageRepo.GetPendingMessages(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending messages: %w", err)
	}
	return messages, nil
}

// BatchCreateMessages 批量创建消息
func (s *MessageService) BatchCreateMessages(ctx context.Context, messages []*model.Message) error {
	// 验证和预处理消息
	for _, message := range messages {
		if err := s.validateMessage(message); err != nil {
			return fmt.Errorf("invalid message: %w", err)
		}

		if message.ID == "" {
			message.ID = s.generateMessageID()
		}

		if message.Status == "" {
			message.Status = model.MessageStatusPending
		}
	}

	// 批量创建
	if err := s.messageRepo.BatchCreate(ctx, messages); err != nil {
		return fmt.Errorf("failed to batch create messages: %w", err)
	}

	logger.Info("Batch created %d messages", len(messages))
	return nil
}

// GetMessageStats 获取消息统计
func (s *MessageService) GetMessageStats(ctx context.Context) (*repository.MessageStats, error) {
	stats, err := s.messageRepo.GetMessageStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get message stats: %w", err)
	}
	return stats, nil
}

// validateMessage 验证消息数据
func (s *MessageService) validateMessage(message *model.Message) error {
	if message.Content == "" {
		return fmt.Errorf("message content is required")
	}

	if message.Recipient == "" {
		return fmt.Errorf("message recipient is required")
	}

	// 根据渠道类型验证收件人格式
	switch message.ChannelType {
	case model.ChannelTypeEmail:
		if !utils.IsEmail(message.Recipient) {
			return fmt.Errorf("invalid email format: %s", message.Recipient)
		}
	case model.ChannelTypeSMS:
		if !utils.IsPhone(message.Recipient) {
			return fmt.Errorf("invalid phone format: %s", message.Recipient)
		}
	}

	return nil
}

// generateMessageID 生成消息ID
func (s *MessageService) generateMessageID() string {
	// TODO 这里需要优化，生成一个雪花id
	return snowflake.GenerateIDString()
}

// DeleteMessage deletes a single message by its ID.
func (s *MessageService) DeleteMessage(ctx context.Context, messageID string) error {
	return s.messageRepo.Delete(ctx, messageID)
}

// BatchDeleteMessages deletes multiple messages by their IDs.
func (s *MessageService) BatchDeleteMessages(ctx context.Context, messageIDs []string) error {
	return s.messageRepo.DeleteBatch(ctx, messageIDs)
}

// MessageFilter 消息过滤器
type MessageFilter struct {
	Status    model.MessageStatus `json:"status"`
	Channel   string              `json:"channel"`
	Source    string              `json:"source"`
	Recipient string              `json:"recipient"`
	StartTime time.Time           `json:"start_time"`
	EndTime   time.Time           `json:"end_time"`
	Page      int                 `json:"page"`
	Size      int                 `json:"size"`
}
