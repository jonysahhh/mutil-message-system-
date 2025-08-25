package channels

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/model"
)

// Channel 渠道接口
type Channel interface {
	// GetType 获取渠道类型
	GetType() model.ChannelType

	// GetName 获取渠道名称
	GetName() string

	// Send 发送消息
	Send(ctx context.Context, message *model.Message) (*SendResult, error)

	// Test 测试渠道连接
	Test(ctx context.Context) error

	// GetConfig 获取渠道配置
	GetConfig() *model.Channel

	// UpdateConfig 更新渠道配置
	UpdateConfig(config *model.Channel) error

	// IsHealthy 检查渠道是否健康
	IsHealthy(ctx context.Context) bool

	// GetStats 获取渠道统计信息
	GetStats(ctx context.Context) (*ChannelStats, error)

	// GetID 获取渠道ID
	GetID() uint
}

// SendResult 发送结果
type SendResult struct {
	Success      bool                   `json:"success"`
	MessageID    string                 `json:"message_id"`
	ChannelID    uint                   `json:"channel_id"`
	ResponseCode string                 `json:"response_code"`
	ResponseMsg  string                 `json:"response_message"`
	ResponseData map[string]interface{} `json:"response_data"`
	SentAt       time.Time              `json:"sent_at"`
	Duration     time.Duration          `json:"duration"`
	Error        string                 `json:"error,omitempty"`
}

// ChannelStats 渠道统计信息
type ChannelStats struct {
	ChannelID    uint      `json:"channel_id"`
	ChannelName  string    `json:"channel_name"`
	ChannelType  string    `json:"channel_type"`
	TotalSent    int64     `json:"total_sent"`
	SuccessCount int64     `json:"success_count"`
	FailedCount  int64     `json:"failed_count"`
	SuccessRate  float64   `json:"success_rate"`
	AvgLatency   float64   `json:"avg_latency"`
	LastSentAt   time.Time `json:"last_sent_at"`
	LastError    string    `json:"last_error,omitempty"`
	LastErrorAt  time.Time `json:"last_error_at,omitempty"`
}

// ChannelFactory 渠道工厂接口
type ChannelFactory interface {
	// CreateChannel 创建渠道实例
	CreateChannel(config *model.Channel) (Channel, error)

	// GetSupportedTypes 获取支持的渠道类型
	GetSupportedTypes() []model.ChannelType

	// ValidateConfig 验证渠道配置
	ValidateConfig(channelType model.ChannelType, config map[string]interface{}) error
}

// BaseChannel 基础渠道实现
type BaseChannel struct {
	config *model.Channel
	stats  *ChannelStats
}

// NewBaseChannel 创建基础渠道
func NewBaseChannel(config *model.Channel) *BaseChannel {
	return &BaseChannel{
		config: config,
		stats: &ChannelStats{
			ChannelID:   config.ID,
			ChannelName: config.Name,
			ChannelType: string(config.Type),
		},
	}
}

// GetType 获取渠道类型
func (c *BaseChannel) GetType() model.ChannelType {
	return c.config.Type
}

// GetName 获取渠道名称
func (c *BaseChannel) GetName() string {
	return c.config.Name
}

// GetConfig 获取渠道配置
func (c *BaseChannel) GetConfig() *model.Channel {
	return c.config
}

// UpdateConfig 更新渠道配置
func (c *BaseChannel) UpdateConfig(config *model.Channel) error {
	c.config = config
	c.stats.ChannelID = config.ID
	c.stats.ChannelName = config.Name
	c.stats.ChannelType = string(config.Type)
	return nil
}

// GetStats 获取渠道统计信息
func (c *BaseChannel) GetStats(ctx context.Context) (*ChannelStats, error) {
	// 计算成功率
	if c.stats.TotalSent > 0 {
		c.stats.SuccessRate = float64(c.stats.SuccessCount) / float64(c.stats.TotalSent) * 100
	}

	return c.stats, nil
}

// UpdateStats 更新统计信息
func (c *BaseChannel) UpdateStats(result *SendResult) {
	c.stats.TotalSent++
	c.stats.LastSentAt = result.SentAt

	if result.Success {
		c.stats.SuccessCount++
	} else {
		c.stats.FailedCount++
		c.stats.LastError = result.Error
		c.stats.LastErrorAt = result.SentAt
	}

	// 更新平均延迟
	if c.stats.TotalSent == 1 {
		c.stats.AvgLatency = float64(result.Duration.Milliseconds())
	} else {
		c.stats.AvgLatency = (c.stats.AvgLatency*float64(c.stats.TotalSent-1) + float64(result.Duration.Milliseconds())) / float64(c.stats.TotalSent)
	}
}

// GetID 获取渠道ID
func (c *BaseChannel) GetID() uint {
	return c.config.ID
}

// ChannelError 渠道错误
type ChannelError struct {
	ChannelID   uint   `json:"channel_id"`
	ChannelName string `json:"channel_name"`
	Code        string `json:"code"`
	Message     string `json:"message"`
	Temporary   bool   `json:"temporary"`
}

// Error 实现error接口
func (e *ChannelError) Error() string {
	return fmt.Sprintf("channel %s (%d): %s - %s", e.ChannelName, e.ChannelID, e.Code, e.Message)
}

// IsTemporary 是否为临时错误
func (e *ChannelError) IsTemporary() bool {
	return e.Temporary
}

// NewChannelError 创建渠道错误
func NewChannelError(channelID uint, channelName, code, message string, temporary bool) *ChannelError {
	return &ChannelError{
		ChannelID:   channelID,
		ChannelName: channelName,
		Code:        code,
		Message:     message,
		Temporary:   temporary,
	}
}

// SendOptions 发送选项
type SendOptions struct {
	Timeout  time.Duration          `json:"timeout"`
	Retries  int                    `json:"retries"`
	Headers  map[string]string      `json:"headers"`
	Metadata map[string]interface{} `json:"metadata"`
	Priority model.Priority         `json:"priority"`
	Async    bool                   `json:"async"`
}

// DefaultSendOptions 默认发送选项
func DefaultSendOptions() *SendOptions {
	return &SendOptions{
		Timeout:  time.Second * 30,
		Retries:  3,
		Headers:  make(map[string]string),
		Metadata: make(map[string]interface{}),
		Priority: model.PriorityMedium,
		Async:    false,
	}
}

// ChannelManager 渠道管理器接口
type ChannelManager interface {
	// RegisterChannel 注册渠道
	RegisterChannel(channel Channel) error

	// UnregisterChannel 注销渠道
	UnregisterChannel(channelID uint) error

	// GetChannel 获取渠道
	GetChannel(channelID uint) (Channel, error)

	// GetChannelsByType 根据类型获取渠道
	GetChannelsByType(channelType model.ChannelType) []Channel

	// GetAllChannels 获取所有渠道
	GetAllChannels() []Channel

	// SendMessage 发送消息
	SendMessage(ctx context.Context, channelID uint, message *model.Message, options *SendOptions) (*SendResult, error)

	// TestChannel 测试渠道
	TestChannel(ctx context.Context, channelID uint) error

	// GetChannelStats 获取渠道统计信息
	GetChannelStats(ctx context.Context, channelID uint) (*ChannelStats, error)

	// GetAllChannelStats 获取所有渠道统计信息
	GetAllChannelStats(ctx context.Context) (map[uint]*ChannelStats, error)

	// LoadChannelsFromConfig 从配置加载渠道
	LoadChannelsFromConfig(configs []*model.Channel) error

	// SelectBestChannel 选择最佳渠道
	SelectBestChannel(ctx context.Context, channelType model.ChannelType) (Channel, error)

	// GetAvailableChannels 获取可用的渠道
	GetAvailableChannels(ctx context.Context, channelType model.ChannelType) []Channel
}
