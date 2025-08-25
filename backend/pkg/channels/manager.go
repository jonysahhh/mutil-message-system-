package channels

import (
	"context"
	"fmt"
	"sync"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
)

// DefaultChannelManager 默认渠道管理器实现
type DefaultChannelManager struct {
	channels map[uint]Channel
	mutex    sync.RWMutex
	factory  ChannelFactory
}

// NewDefaultChannelManager 创建默认渠道管理器
func NewDefaultChannelManager(factory ChannelFactory) *DefaultChannelManager {
	return &DefaultChannelManager{
		channels: make(map[uint]Channel),
		factory:  factory,
	}
}

// RegisterChannel 注册渠道
func (m *DefaultChannelManager) RegisterChannel(channel Channel) error {
	if channel == nil {
		return fmt.Errorf("channel cannot be nil")
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()

	channelID := channel.GetID()
	if channelID == 0 {
		return fmt.Errorf("channel ID cannot be zero")
	}

	m.channels[channelID] = channel
	logger.Info("Registered channel: %s (ID: %d, Type: %s)",
		channel.GetName(), channelID, channel.GetType())

	return nil
}

// UnregisterChannel 注销渠道
func (m *DefaultChannelManager) UnregisterChannel(channelID uint) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	channel, exists := m.channels[channelID]
	if !exists {
		return fmt.Errorf("channel with ID %d not found", channelID)
	}

	delete(m.channels, channelID)
	logger.Info("Unregistered channel: %s (ID: %d)", channel.GetName(), channelID)

	return nil
}

// GetChannel 获取渠道
func (m *DefaultChannelManager) GetChannel(channelID uint) (Channel, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	channel, exists := m.channels[channelID]
	if !exists {
		return nil, fmt.Errorf("channel with ID %d not found", channelID)
	}

	return channel, nil
}

// GetChannelsByType 根据类型获取渠道
func (m *DefaultChannelManager) GetChannelsByType(channelType model.ChannelType) []Channel {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var channels []Channel
	for _, channel := range m.channels {
		if channel.GetType() == channelType {
			channels = append(channels, channel)
		}
	}

	return channels
}

// GetAllChannels 获取所有渠道
func (m *DefaultChannelManager) GetAllChannels() []Channel {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var channels []Channel
	for _, channel := range m.channels {
		channels = append(channels, channel)
	}

	return channels
}

// SendMessage 发送消息
func (m *DefaultChannelManager) SendMessage(ctx context.Context, channelID uint, message *model.Message, options *SendOptions) (*SendResult, error) {
	// 获取渠道
	channel, err := m.GetChannel(channelID)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}

	// 检查渠道是否健康
	if !channel.IsHealthy(ctx) {
		return nil, NewChannelError(channelID, channel.GetName(), "UNHEALTHY", "channel is not healthy", true)
	}

	// 设置默认选项
	if options == nil {
		options = DefaultSendOptions()
	}

	// 创建带超时的上下文
	sendCtx := ctx
	if options.Timeout > 0 {
		var cancel context.CancelFunc
		sendCtx, cancel = context.WithTimeout(ctx, options.Timeout)
		defer cancel()
	}

	// 发送消息
	result, err := channel.Send(sendCtx, message)
	if err != nil {
		logger.Error("Failed to send message %s via channel %s: %v",
			message.ID, channel.GetName(), err)
		return result, err
	}

	logger.Info("Successfully sent message %s via channel %s",
		message.ID, channel.GetName())

	return result, nil
}

// TestChannel 测试渠道
func (m *DefaultChannelManager) TestChannel(ctx context.Context, channelID uint) error {
	channel, err := m.GetChannel(channelID)
	if err != nil {
		return fmt.Errorf("failed to get channel: %w", err)
	}

	return channel.Test(ctx)
}

// GetChannelStats 获取渠道统计信息
func (m *DefaultChannelManager) GetChannelStats(ctx context.Context, channelID uint) (*ChannelStats, error) {
	channel, err := m.GetChannel(channelID)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}

	return channel.GetStats(ctx)
}

// GetAllChannelStats 获取所有渠道统计信息
func (m *DefaultChannelManager) GetAllChannelStats(ctx context.Context) (map[uint]*ChannelStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := make(map[uint]*ChannelStats)
	for channelID, channel := range m.channels {
		channelStats, err := channel.GetStats(ctx)
		if err != nil {
			logger.Error("Failed to get stats for channel %d: %v", channelID, err)
			continue
		}
		stats[channelID] = channelStats
	}

	return stats, nil
}

// LoadChannelsFromConfig 从配置加载渠道
func (m *DefaultChannelManager) LoadChannelsFromConfig(channels []*model.Channel) error {
	for _, c := range channels {
		if !c.Enabled {
			logger.Debug("Skipping disabled channel: %s", c.Name)
			continue
		}

		channel, err := m.factory.CreateChannel(c)
		if err != nil {
			logger.Error("Failed to create channel %s: %v", c.Name, err)
			continue
		}

		if err := m.RegisterChannel(channel); err != nil {
			logger.Error("Failed to register channel %s: %v", c.Name, err)
			continue
		}
	}

	return nil
}

// HealthCheck 健康检查所有渠道
func (m *DefaultChannelManager) HealthCheck(ctx context.Context) map[uint]bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	health := make(map[uint]bool)
	for channelID, channel := range m.channels {
		health[channelID] = channel.IsHealthy(ctx)
	}

	return health
}

// GetAvailableChannels 获取可用的渠道（按类型）
func (m *DefaultChannelManager) GetAvailableChannels(ctx context.Context, channelType model.ChannelType) []Channel {
	channels := m.GetChannelsByType(channelType)
	var availableChannels []Channel

	for _, channel := range channels {
		if channel.IsHealthy(ctx) {
			availableChannels = append(availableChannels, channel)
		}
	}

	return availableChannels
}

// SelectBestChannel 选择最佳渠道（基于负载均衡和健康状态）
func (m *DefaultChannelManager) SelectBestChannel(ctx context.Context, channelType model.ChannelType) (Channel, error) {
	availableChannels := m.GetAvailableChannels(ctx, channelType)
	if len(availableChannels) == 0 {
		return nil, fmt.Errorf("no available channels for type %s", channelType)
	}

	// 简单的轮询选择策略
	// TODO: 可以实现更复杂的负载均衡策略
	bestChannel := availableChannels[0]
	bestSuccessRate := 0.0

	for _, channel := range availableChannels {
		stats, err := channel.GetStats(ctx)
		if err != nil {
			continue
		}

		if stats.SuccessRate > bestSuccessRate {
			bestSuccessRate = stats.SuccessRate
			bestChannel = channel
		}
	}

	return bestChannel, nil
}

// RefreshChannels 刷新渠道配置
func (m *DefaultChannelManager) RefreshChannels(configs []*model.Channel) error {
	// 清空现有渠道
	m.mutex.Lock()
	m.channels = make(map[uint]Channel)
	m.mutex.Unlock()

	// 重新加载渠道
	return m.LoadChannelsFromConfig(configs)
}
