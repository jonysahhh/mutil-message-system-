package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Channel 渠道模型（字典表，保持自增ID）
type Channel struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
	Type           ChannelType    `json:"type" gorm:"size:20;not null"`
	Name           string         `json:"name" gorm:"size:100;not null"`
	Description    string         `json:"description" gorm:"type:text"`
	Endpoint       string         `json:"endpoint" gorm:"size:500"`
	AuthConfig     JSON           `json:"auth_config" gorm:"type:jsonb"`
	Settings       JSON           `json:"settings" gorm:"type:jsonb"`
	MaxConcurrency int            `json:"max_concurrency" gorm:"default:10"`
	Timeout        int            `json:"timeout" gorm:"default:30"`
	MaxRetries     int            `json:"max_retries" gorm:"default:3"`
	Enabled        bool           `json:"enabled" gorm:"default:true"`
	Status         ChannelStatus  `json:"status" gorm:"size:20;default:unknown"`
	Messages       []Message      `json:"messages,omitempty" gorm:"-"`
	SendRecords    []SendRecord   `json:"send_records,omitempty" gorm:"-"`
}

// TableName 指定表名
func (Channel) TableName() string {
	return "channels"
}

// IsAvailable 检查渠道是否可用
func (c *Channel) IsAvailable() bool {
	return c.Enabled && c.Status != "error"
}

// GetAuthConfig 获取认证配置
func (c *Channel) GetAuthConfig() map[string]interface{} {
	if c.AuthConfig == nil {
		return make(map[string]interface{})
	}
	return c.AuthConfig
}

// GetSettings 获取设置
func (c *Channel) GetSettings() map[string]interface{} {
	if c.Settings == nil {
		return make(map[string]interface{})
	}
	return c.Settings
}

// JSON 自定义JSON类型，用于处理JSONB字段
type JSON map[string]interface{}

// Value 实现driver.Valuer接口
func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现sql.Scanner接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSON", value)
	}

	return json.Unmarshal(bytes, j)
}

// ChannelStats 渠道统计信息
type ChannelStats struct {
	ChannelID    uint    `json:"channel_id"`
	ChannelName  string  `json:"channel_name"`
	ChannelType  string  `json:"channel_type"`
	TotalSent    int64   `json:"total_sent"`
	SuccessCount int64   `json:"success_count"`
	FailedCount  int64   `json:"failed_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgLatency   float64 `json:"avg_latency"`
}

// ChannelConfig 渠道配置结构
type ChannelConfig struct {
	// 邮件配置
	SMTP *SMTPConfig `json:"smtp,omitempty"`

	// 短信配置
	SMS *SMSConfig `json:"sms,omitempty"`

	// 推送配置
	Push *PushConfig `json:"push,omitempty"`

	// Webhook配置
	Webhook *WebhookConfig `json:"webhook,omitempty"`
}

// SMTPConfig SMTP邮件配置
type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	UseTLS   bool   `json:"use_tls"`
	UseSSL   bool   `json:"use_ssl"`
}

// SMSConfig 短信配置
type SMSConfig struct {
	Provider  string `json:"provider"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	SignName  string `json:"sign_name"`
}

// PushConfig 推送配置
type PushConfig struct {
	Provider     string `json:"provider"`
	AppKey       string `json:"app_key"`
	MasterSecret string `json:"master_secret"`
	Production   bool   `json:"production"`
}

// WebhookConfig Webhook配置
type WebhookConfig struct {
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers"`
	ContentType string            `json:"content_type"`
	Timeout     int               `json:"timeout"`
	MaxRetries  int               `json:"max_retries"`
}
