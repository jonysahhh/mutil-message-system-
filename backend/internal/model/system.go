package model

import (
	"time"

	"gorm.io/gorm"
)

// AuditLog 审计日志模型
type AuditLog struct {
	ID         string         `json:"id" gorm:"primaryKey"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
	UserID     *string        `json:"user_id"`
	User       *User          `json:"user,omitempty" gorm:"-"`
	Action     string         `json:"action" gorm:"size:50;not null"`
	Resource   string         `json:"resource" gorm:"size:50;not null"`
	ResourceID string         `json:"resource_id" gorm:"size:50"`
	OldValues  JSON           `json:"old_values" gorm:"type:jsonb"`
	NewValues  JSON           `json:"new_values" gorm:"type:jsonb"`
	IPAddress  string         `json:"ip_address" gorm:"type:inet" swaggertype:"string" example:"192.168.1.1"`
	UserAgent  string         `json:"user_agent" gorm:"type:text"`
}

// TableName 指定表名
func (AuditLog) TableName() string {
	return "audit_logs"
}

// SystemStats 系统统计信息
type SystemStats struct {
	TotalMessages     int64   `json:"total_messages"`
	TotalChannels     int64   `json:"total_channels"`
	TotalUsers        int64   `json:"total_users"`
	TotalTemplates    int64   `json:"total_templates"`
	ActiveChannels    int64   `json:"active_channels"`
	SuccessRate       float64 `json:"success_rate"`
	AvgProcessingTime float64 `json:"avg_processing_time"`
	QueueLength       int64   `json:"queue_length"`
}

// HealthStatus 健康状态
type HealthStatus struct {
	Status    string                   `json:"status"`
	Timestamp time.Time                `json:"timestamp"`
	Services  map[string]ServiceHealth `json:"services"`
}

// ServiceHealth 服务健康状态
type ServiceHealth struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Latency string `json:"latency,omitempty"`
}

// ConfigRequest 配置请求
type ConfigRequest struct {
	Key         string     `json:"key" binding:"required"`
	Value       string     `json:"value" binding:"required"`
	Description string     `json:"description"`
	Type        ConfigType `json:"type"`
	Category    string     `json:"category"`
	IsSensitive bool       `json:"is_sensitive"`
}
