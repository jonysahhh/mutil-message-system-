package service

import (
	"context"
	"fmt"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"

	"gorm.io/gorm"
)

// ChannelService 渠道服务
type ChannelService struct {
	channelRepo *repository.ChannelRepository
	db          *gorm.DB
}

// NewChannelService 创建渠道服务
func NewChannelService(channelRepo *repository.ChannelRepository, db *gorm.DB) *ChannelService {
	return &ChannelService{
		channelRepo: channelRepo,
		db:          db,
	}
}

// CreateChannel 创建渠道
func (s *ChannelService) CreateChannel(ctx context.Context, channel *model.Channel) error {
	// 验证渠道数据
	if err := s.validateChannel(channel); err != nil {
		return err
	}

	// 创建渠道
	if err := s.channelRepo.Create(ctx, channel); err != nil {
		return fmt.Errorf("failed to create channel: %w", err)
	}

	logger.Info("Created channel: %s", channel.Name)
	return nil
}

// GetChannel 获取渠道
func (s *ChannelService) GetChannel(ctx context.Context, id uint) (*model.Channel, error) {
	channel, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}
	return channel, nil
}

// UpdateChannel 更新渠道
func (s *ChannelService) UpdateChannel(ctx context.Context, channel *model.Channel) error {
	// 验证渠道数据
	if err := s.validateChannel(channel); err != nil {
		return err
	}

	// 更新渠道
	if err := s.channelRepo.Update(ctx, channel); err != nil {
		return fmt.Errorf("failed to update channel: %w", err)
	}

	logger.Info("Updated channel: %s", channel.Name)
	return nil
}

// DeleteChannel 删除渠道
func (s *ChannelService) DeleteChannel(ctx context.Context, id uint) error {
	// 检查渠道是否存在
	_, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("channel not found: %w", err)
	}

	// 删除渠道
	if err := s.channelRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete channel: %w", err)
	}

	logger.Info("Deleted channel: %d", id)
	return nil
}

// GetChannels 获取渠道列表
func (s *ChannelService) GetChannels(ctx context.Context, filter *ChannelFilter) ([]*model.Channel, int64, error) {
	if filter == nil {
		filter = &ChannelFilter{Page: 1, Size: 10}
	}

	// 计算偏移量
	offset := (filter.Page - 1) * filter.Size

	// 构建过滤条件
	filters := make(map[string]interface{})
	if filter.Type != "" {
		filters["type"] = filter.Type
	}
	if filter.Status != "" {
		filters["status"] = filter.Status
	}
	if filter.Name != "" {
		filters["name"] = filter.Name
	}

	channels, total, err := s.channelRepo.List(ctx, offset, filter.Size, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get channels: %w", err)
	}

	return channels, total, nil
}

// GetChannelsByType 根据类型获取渠道
func (s *ChannelService) GetChannelsByType(ctx context.Context, channelType model.ChannelType) ([]*model.Channel, error) {
	channels, err := s.channelRepo.GetByType(ctx, channelType)
	if err != nil {
		return nil, fmt.Errorf("failed to get channels by type: %w", err)
	}
	return channels, nil
}

// GetActiveChannels 获取活跃渠道
func (s *ChannelService) GetActiveChannels(ctx context.Context) ([]*model.Channel, error) {
	channels, err := s.channelRepo.GetActiveChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active channels: %w", err)
	}
	return channels, nil
}

// TestChannel 测试渠道连接
func (s *ChannelService) TestChannel(ctx context.Context, id uint) error {
	channel, err := s.channelRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("channel not found: %w", err)
	}

	// 这里可以添加实际的渠道测试逻辑
	// 根据渠道类型进行不同的测试
	switch channel.Type {
	case model.ChannelTypeEmail:
		// 测试SMTP连接
		return s.testEmailChannel(channel)
	case model.ChannelTypeSMS:
		// 测试SMS服务
		return s.testSMSChannel(channel)
	case model.ChannelTypeWebhook:
		// 测试Webhook连接
		return s.testWebhookChannel(channel)
	default:
		return fmt.Errorf("unsupported channel type: %s", channel.Type)
	}
}

// validateChannel 验证渠道数据
func (s *ChannelService) validateChannel(channel *model.Channel) error {
	if channel.Name == "" {
		return fmt.Errorf("channel name is required")
	}

	if channel.Type == "" {
		return fmt.Errorf("channel type is required")
	}

	// 根据渠道类型验证配置
	switch channel.Type {
	case model.ChannelTypeEmail:
		return s.validateEmailChannel(channel)
	case model.ChannelTypeSMS:
		return s.validateSMSChannel(channel)
	case model.ChannelTypeWebhook:
		return s.validateWebhookChannel(channel)
	default:
		return fmt.Errorf("unsupported channel type: %s", channel.Type)
	}
}

// validateEmailChannel 验证邮件渠道
func (s *ChannelService) validateEmailChannel(channel *model.Channel) error {
	config := channel.AuthConfig
	if config["from"] == nil || config["from"] == "" {
		return fmt.Errorf("email from is required")
	}
	if config["password"] == nil {
		return fmt.Errorf("email password is required")
	}
	if config["username"] == nil || config["username"] == "" {
		return fmt.Errorf("email username is required")
	}
	return nil
}

// validateSMSChannel 验证短信渠道
func (s *ChannelService) validateSMSChannel(channel *model.Channel) error {
	config := channel.AuthConfig
	if config["access_key"] == nil || config["access_key"] == "" {
		return fmt.Errorf("SMS API key is required")
	}
	return nil
}

// validateWebhookChannel 验证Webhook渠道
func (s *ChannelService) validateWebhookChannel(channel *model.Channel) error {
	config := channel.AuthConfig
	if config["url"] == nil || config["url"] == "" {
		return fmt.Errorf("webhook URL is required")
	}
	return nil
}

// testEmailChannel 测试邮件渠道
func (s *ChannelService) testEmailChannel(channel *model.Channel) error {
	//TODO 这里可以添加实际的SMTP连接测试
	logger.Info("Testing email channel: %s", channel.Name)
	return nil
}

// testSMSChannel 测试短信渠道
func (s *ChannelService) testSMSChannel(channel *model.Channel) error {
	//TODO 这里可以添加实际的SMS服务测试
	logger.Info("Testing SMS channel: %s", channel.Name)
	return nil
}

// testWebhookChannel 测试Webhook渠道
func (s *ChannelService) testWebhookChannel(channel *model.Channel) error {
	//TODO 这里可以添加实际的Webhook连接测试
	logger.Info("Testing webhook channel: %s", channel.Name)
	return nil
}

// ChannelFilter 渠道过滤器
type ChannelFilter struct {
	Type   string `json:"type"`
	Status string `json:"status"`
	Name   string `json:"name"`
	Page   int    `json:"page"`
	Size   int    `json:"size"`
}
