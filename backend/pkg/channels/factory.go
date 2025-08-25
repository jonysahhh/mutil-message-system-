package channels

import (
	"fmt"

	"multi-message-system/internal/model"
)

// DefaultChannelFactory 默认渠道工厂实现
type DefaultChannelFactory struct{}

// NewDefaultChannelFactory 创建默认渠道工厂
func NewDefaultChannelFactory() *DefaultChannelFactory {
	return &DefaultChannelFactory{}
}

// CreateChannel 创建渠道实例
func (f *DefaultChannelFactory) CreateChannel(config *model.Channel) (Channel, error) {
	if config == nil {
		return nil, fmt.Errorf("channel config cannot be nil")
	}

	// 验证配置
	if err := f.ValidateConfig(config.Type, config.AuthConfig); err != nil {
		return nil, fmt.Errorf("invalid channel config: %w", err)
	}

	switch config.Type {
	case model.ChannelTypeEmail:
		return NewEmailChannel(config)
	case model.ChannelTypeSMS:
		return NewSMSChannel(config)
	case model.ChannelTypeWebhook:
		return NewWebhookChannel(config)
	default:
		return nil, fmt.Errorf("unsupported channel type: %s", config.Type)
	}
}

// GetSupportedTypes 获取支持的渠道类型
func (f *DefaultChannelFactory) GetSupportedTypes() []model.ChannelType {
	return []model.ChannelType{
		model.ChannelTypeEmail,
		model.ChannelTypeSMS,
		model.ChannelTypeWebhook,
	}
}

// ValidateConfig 验证渠道配置
func (f *DefaultChannelFactory) ValidateConfig(channelType model.ChannelType, config map[string]interface{}) error {
	if config == nil {
		return fmt.Errorf("channel config cannot be nil")
	}

	switch channelType {
	case model.ChannelTypeEmail:
		return ValidateEmailConfig(config)
	case model.ChannelTypeSMS:
		return ValidateSMSConfig(config)
	case model.ChannelTypeWebhook:
		return ValidateWebhookConfig(config)
	default:
		return fmt.Errorf("unsupported channel type: %s", channelType)
	}
}

// ChannelConfigTemplate 渠道配置模板
type ChannelConfigTemplate struct {
	Type        model.ChannelType      `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Fields      []ChannelConfigField   `json:"fields"`
	Example     map[string]interface{} `json:"example"`
}

// ChannelConfigField 渠道配置字段
type ChannelConfigField struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Required    bool        `json:"required"`
	Description string      `json:"description"`
	Default     interface{} `json:"default,omitempty"`
	Options     []string    `json:"options,omitempty"`
	Validation  string      `json:"validation,omitempty"`
}

// GetConfigTemplates 获取配置模板
func (f *DefaultChannelFactory) GetConfigTemplates() []ChannelConfigTemplate {
	return []ChannelConfigTemplate{
		{
			Type:        model.ChannelTypeEmail,
			Name:        "Email Channel",
			Description: "SMTP email channel for sending emails",
			Fields: []ChannelConfigField{
				{Name: "host", Type: "string", Required: true, Description: "SMTP server host"},
				{Name: "port", Type: "number", Required: false, Description: "SMTP server port", Default: 587},
				{Name: "username", Type: "string", Required: true, Description: "SMTP username"},
				{Name: "password", Type: "string", Required: true, Description: "SMTP password"},
				{Name: "from", Type: "string", Required: false, Description: "From email address"},
				{Name: "use_tls", Type: "boolean", Required: false, Description: "Use TLS encryption", Default: true},
				{Name: "use_ssl", Type: "boolean", Required: false, Description: "Use SSL encryption", Default: false},
			},
			Example: map[string]interface{}{
				"host":     "smtp.gmail.com",
				"port":     587,
				"username": "your-email@gmail.com",
				"password": "your-app-password",
				"from":     "your-email@gmail.com",
				"use_tls":  true,
				"use_ssl":  false,
			},
		},
		{
			Type:        model.ChannelTypeSMS,
			Name:        "SMS Channel",
			Description: "SMS channel for sending text messages",
			Fields: []ChannelConfigField{
				{Name: "provider", Type: "string", Required: true, Description: "SMS provider", Options: []string{"aliyun", "tencent", "huawei", "aws"}},
				{Name: "access_key", Type: "string", Required: true, Description: "Access key"},
				{Name: "secret_key", Type: "string", Required: true, Description: "Secret key"},
				{Name: "region", Type: "string", Required: false, Description: "Service region", Default: "cn-hangzhou"},
				{Name: "sign_name", Type: "string", Required: false, Description: "SMS signature name"},
			},
			Example: map[string]interface{}{
				"provider":   "aliyun",
				"access_key": "your-access-key",
				"secret_key": "your-secret-key",
				"region":     "cn-hangzhou",
				"sign_name":  "Your Company",
			},
		},
		{
			Type:        model.ChannelTypeWebhook,
			Name:        "Webhook Channel",
			Description: "HTTP webhook channel for sending data to external services",
			Fields: []ChannelConfigField{
				{Name: "url", Type: "string", Required: true, Description: "Webhook URL"},
				{Name: "method", Type: "string", Required: false, Description: "HTTP method", Default: "POST", Options: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}},
				{Name: "timeout", Type: "number", Required: false, Description: "Request timeout in seconds", Default: 30},
				{Name: "max_retries", Type: "number", Required: false, Description: "Maximum retry attempts", Default: 3},
				{Name: "content_type", Type: "string", Required: false, Description: "Content type", Default: "application/json"},
			},
			Example: map[string]interface{}{
				"url":          "https://api.example.com/webhook",
				"method":       "POST",
				"timeout":      30,
				"max_retries":  3,
				"content_type": "application/json",
			},
		},
	}
}

// CreateChannelFromTemplate 从模板创建渠道
func (f *DefaultChannelFactory) CreateChannelFromTemplate(channelType model.ChannelType, name string, config map[string]interface{}) (*model.Channel, error) {
	// 验证配置
	if err := f.ValidateConfig(channelType, config); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// 创建渠道模型
	channel := &model.Channel{
		Type:           channelType,
		Name:           name,
		AuthConfig:     config,
		Settings:       make(map[string]interface{}),
		MaxConcurrency: 10,
		Timeout:        30,
		MaxRetries:     3,
		Enabled:        true,
		Status:         model.ChannelStatusUnknown,
	}

	return channel, nil
}
