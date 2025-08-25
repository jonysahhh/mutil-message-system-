package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// MessageRepository 消息仓库
type MessageRepository struct {
	db *gorm.DB
}

// NewMessageRepository 创建消息仓库
func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// 获取发送记录
func (r *MessageRepository) GetSendRecords(ctx context.Context, messageID string) ([]*model.SendRecord, error) {
	var records []*model.SendRecord
	err := r.db.WithContext(ctx).Where("message_id = ?", messageID).Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// Create 创建消息
func (r *MessageRepository) Create(ctx context.Context, message *model.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}

// GetByID 根据ID获取消息
func (r *MessageRepository) GetByID(ctx context.Context, id string) (*model.Message, error) {
	var message model.Message
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&message).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

// Update 更新消息
func (r *MessageRepository) Update(ctx context.Context, message *model.Message) error {
	return r.db.WithContext(ctx).Save(message).Error
}

// Delete deletes a message by its ID.
func (r *MessageRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.Message{}, "id = ?", id).Error
}

// DeleteBatch deletes multiple messages by their IDs.
func (r *MessageRepository) DeleteBatch(ctx context.Context, ids []string) error {
	return r.db.WithContext(ctx).Delete(&model.Message{}, "id IN ?", ids).Error
}

// UpdateStatus 更新消息状态
func (r *MessageRepository) UpdateStatus(ctx context.Context, id string, status model.MessageStatus) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).Where("id = ?", id).Update("status", status).Error
}

// List 获取消息列表
func (r *MessageRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]*model.Message, int64, error) {
	var messages []*model.Message
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Message{})

	// 应用过滤条件
	for key, value := range filters {
		if value != nil && value != "" {
			switch key {
			case "status":
				query = query.Where("status = ?", value)
			case "channel_type":
				query = query.Where("channel_type = ?", value)
			case "source":
				query = query.Where("source = ?", value)
			case "recipient":
				query = query.Where("recipient LIKE ?", "%"+value.(string)+"%")
			case "start_time":
				query = query.Where("created_at >= ?", value)
			case "end_time":
				query = query.Where("created_at <= ?", value)
			}
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取数据
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&messages).Error
	return messages, total, err
}

// GetPendingMessages 获取待处理消息
func (r *MessageRepository) GetPendingMessages(ctx context.Context, limit int) ([]*model.Message, error) {
	var messages []*model.Message
	err := r.db.WithContext(ctx).
		Where("status = ?", model.MessageStatusPending).
		Order("priority DESC, created_at ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

// GetMessagesByStatus 根据状态获取消息
func (r *MessageRepository) GetMessagesByStatus(ctx context.Context, status model.MessageStatus, limit int) ([]*model.Message, error) {
	var messages []*model.Message
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

// GetMessageStats 获取消息统计
func (r *MessageRepository) GetMessageStats(ctx context.Context) (*MessageStats, error) {
	var stats MessageStats

	// 总消息数
	r.db.WithContext(ctx).Model(&model.Message{}).Count(&stats.Total)

	// 各状态消息数
	r.db.WithContext(ctx).Model(&model.Message{}).Where("status = ?", model.MessageStatusSuccess).Count(&stats.Sent)
	r.db.WithContext(ctx).Model(&model.Message{}).Where("status = ?", model.MessageStatusFailed).Count(&stats.Failed)
	r.db.WithContext(ctx).Model(&model.Message{}).Where("status = ?", model.MessageStatusPending).Count(&stats.Pending)

	return &stats, nil
}

// BatchCreate 批量创建消息
func (r *MessageRepository) BatchCreate(ctx context.Context, messages []*model.Message) error {
	return r.db.WithContext(ctx).CreateInBatches(messages, 100).Error
}

// BatchUpdateStatus 批量更新状态
func (r *MessageRepository) BatchUpdateStatus(ctx context.Context, ids []string, status model.MessageStatus) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).Where("id IN ?", ids).Update("status", status).Error
}

// CreateSendRecord 创建发送记录
func (r *MessageRepository) CreateSendRecord(ctx context.Context, record *model.SendRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// MessageStats 消息统计
type MessageStats struct {
	Total   int64 `json:"total"`
	Sent    int64 `json:"sent"`
	Failed  int64 `json:"failed"`
	Pending int64 `json:"pending"`
}
