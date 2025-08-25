package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// ChannelRepository 渠道仓库
type ChannelRepository struct {
	db *gorm.DB
}

// NewChannelRepository 创建渠道仓库
func NewChannelRepository(db *gorm.DB) *ChannelRepository {
	return &ChannelRepository{db: db}
}

// Create 创建渠道
func (r *ChannelRepository) Create(ctx context.Context, channel *model.Channel) error {
	return r.db.WithContext(ctx).Create(channel).Error
}

// GetByID 根据ID获取渠道
func (r *ChannelRepository) GetByID(ctx context.Context, id uint) (*model.Channel, error) {
	var channel model.Channel
	err := r.db.WithContext(ctx).First(&channel, id).Error
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

// Update 更新渠道
func (r *ChannelRepository) Update(ctx context.Context, channel *model.Channel) error {
	return r.db.WithContext(ctx).Save(channel).Error
}

// Delete 删除渠道
func (r *ChannelRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Channel{}, id).Error
}

// List 获取渠道列表
func (r *ChannelRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]*model.Channel, int64, error) {
	var channels []*model.Channel
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Channel{})

	// 应用过滤条件
	for key, value := range filters {
		if value != nil && value != "" {
			switch key {
			case "type":
				query = query.Where("type = ?", value)
			case "status":
				query = query.Where("status = ?", value)
			case "name":
				query = query.Where("name LIKE ?", "%"+value.(string)+"%")
			}
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取数据
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&channels).Error
	return channels, total, err
}

// GetByType 根据类型获取渠道
func (r *ChannelRepository) GetByType(ctx context.Context, channelType model.ChannelType) ([]*model.Channel, error) {
	var channels []*model.Channel
	err := r.db.WithContext(ctx).Where("type = ? AND status = ?", channelType, model.StatusActive).Find(&channels).Error
	return channels, err
}

// GetActiveChannels 获取活跃渠道
func (r *ChannelRepository) GetActiveChannels(ctx context.Context) ([]*model.Channel, error) {
	var channels []*model.Channel
	err := r.db.WithContext(ctx).Where("status = ?", model.StatusActive).Find(&channels).Error
	return channels, err
}

// GetEnabledChannels 获取启用的渠道
func (r *ChannelRepository) GetEnabledChannels(ctx context.Context) ([]*model.Channel, error) {
	var channels []*model.Channel
	err := r.db.WithContext(ctx).Where("enabled = ?", true).Find(&channels).Error
	return channels, err
}

// UpdateStatus 更新渠道状态
func (r *ChannelRepository) UpdateStatus(ctx context.Context, id uint, status model.Status) error {
	return r.db.WithContext(ctx).Model(&model.Channel{}).Where("id = ?", id).Update("status", status).Error
}

// GetChannelStats 获取渠道统计
func (r *ChannelRepository) GetChannelStats(ctx context.Context, channelID uint) (*ChannelStats, error) {
	var stats ChannelStats

	// 这里可以添加更复杂的统计查询
	// 暂时返回基本统计
	stats.ChannelID = channelID
	stats.TotalMessages = 0
	stats.SuccessMessages = 0
	stats.FailedMessages = 0

	return &stats, nil
}

// ChannelStats 渠道统计
type ChannelStats struct {
	ChannelID       uint  `json:"channel_id"`
	TotalMessages   int64 `json:"total_messages"`
	SuccessMessages int64 `json:"success_messages"`
	FailedMessages  int64 `json:"failed_messages"`
}
