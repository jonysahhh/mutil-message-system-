package model

import (
	"multi-message-system/pkg/snowflake"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Message 消息模型
type Message struct {
	ID             string         `json:"id" gorm:"primaryKey"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
	Title          string         `json:"title" gorm:"size:255"`
	Content        string         `json:"content" gorm:"type:text"`
	ContentType    ContentType    `json:"content_type" gorm:"size:20;default:text"`
	Recipient      string         `json:"recipient" gorm:"size:255;not null"`
	ChannelType    ChannelType    `json:"channel_type" gorm:"size:20;not null"`
	ChannelID      *uint          `json:"channel_id"`
	Channel        *Channel       `json:"channel,omitempty" gorm:"-"`
	TemplateID     *uint          `json:"template_id"`
	Template       *Template      `json:"template,omitempty" gorm:"-"`
	RoutingRuleID  *uint          `json:"routing_rule_id"`
	RoutingRule    *RoutingRule   `json:"routing_rule,omitempty" gorm:"-"`
	Source         string         `json:"source" gorm:"size:100"`
	Priority       Priority       `json:"priority" gorm:"size:10;default:medium"`
	Status         MessageStatus  `json:"status" gorm:"size:20;default:pending"`
	ScheduledAt    *time.Time     `json:"scheduled_at"`
	SentAt         *time.Time     `json:"sent_at"`
	FailedAt       *time.Time     `json:"failed_at"`
	RetryCount     int            `json:"retry_count" gorm:"default:0"`
	MaxRetries     int            `json:"max_retries" gorm:"default:3"`
	ErrorMessage   string         `json:"error_message" gorm:"type:text"`
	Metadata       JSON           `json:"metadata" gorm:"type:jsonb"`
	RequestID      string         `json:"request_id" gorm:"size:100"`
	APIVersion     string         `json:"api_version" gorm:"size:10"`
	ClientIP       string         `json:"client_ip" gorm:"type:inet" swaggertype:"string" example:"192.168.1.1"`
	ProcessingTime *int           `json:"processing_time"` // 处理时间(毫秒)
	SendRecords    []SendRecord   `json:"send_records,omitempty" gorm:"-"`
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// BeforeCreate GORM钩子，创建前生成ID
func (m *Message) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		// 这里应该使用雪花ID生成器
		// m.ID = snowflake.GenerateID()
		// 暂时使用时间戳作为ID
		m.ID = snowflake.GenerateIDString()
	}
	return nil
}

// generateMessageID 生成消息ID
func generateMessageID() string {
	return "MSG_" + time.Now().Format("20060102_150405") + "_" + uuid.New().String()[:8]
}

// IsExpired 检查消息是否过期
func (m *Message) IsExpired() bool {
	if m.ScheduledAt == nil {
		return false
	}
	// 如果计划发送时间超过24小时，认为过期
	return time.Since(*m.ScheduledAt) > 24*time.Hour
}

// CanRetry 检查是否可以重试
func (m *Message) CanRetry() bool {
	return m.Status == "failed" && m.RetryCount < m.MaxRetries
}

// MarkAsProcessing 标记为处理中
func (m *Message) MarkAsProcessing() {
	m.Status = "processing"
	m.UpdatedAt = time.Now()
}

// MarkAsSuccess 标记为成功
func (m *Message) MarkAsSuccess(processingTime int) {
	m.Status = "success"
	now := time.Now()
	m.SentAt = &now
	m.ProcessingTime = &processingTime
	m.UpdatedAt = now
}

// MarkAsFailed 标记为失败
func (m *Message) MarkAsFailed(errorMsg string) {
	m.Status = "failed"
	m.ErrorMessage = errorMsg
	now := time.Now()
	m.FailedAt = &now
	m.RetryCount++
	m.UpdatedAt = now
}

// SendRecord 发送记录模型
type SendRecord struct {
	ID              string         `json:"id" gorm:"primaryKey"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
	MessageID       string         `json:"message_id" gorm:"not null"`
	Message         *Message       `json:"message,omitempty" gorm:"-"`
	ChannelID       uint           `json:"channel_id"`
	Channel         *Channel       `json:"channel,omitempty" gorm:"-"`
	Status          string         `json:"status" gorm:"size:20;not null"`
	ResponseCode    string         `json:"response_code" gorm:"size:10"`
	ResponseMessage string         `json:"response_message" gorm:"type:text"`
	ResponseData    JSON           `json:"response_data" gorm:"type:jsonb"`
	AttemptCount    int            `json:"attempt_count" gorm:"default:1"`
	ProcessingTime  *int           `json:"processing_time"` // 处理时间(毫秒)
}

// TableName 指定表名
func (SendRecord) TableName() string {
	return "send_records"
}

// MessageStats 消息统计信息
type MessageStats struct {
	Total             int64   `json:"total"`
	Success           int64   `json:"success"`
	Failed            int64   `json:"failed"`
	Processing        int64   `json:"processing"`
	Pending           int64   `json:"pending"`
	SuccessRate       float64 `json:"success_rate"`
	AvgProcessingTime float64 `json:"avg_processing_time"`
}

// MessageFilter 消息过滤条件
type MessageFilter struct {
	MessageID string        `json:"message_id"`
	Channel   string        `json:"channel"`
	Status    MessageStatus `json:"status"`
	Source    string        `json:"source"`
	Recipient string        `json:"recipient"`
	TimeRange []time.Time   `json:"time_range"`
	Page      int           `json:"page"`
	Size      int           `json:"size"`
}

// MessageRequest 消息发送请求
type MessageRequest struct {
	Title       string                 `json:"title"`
	Content     string                 `json:"content" binding:"required"`
	ContentType ContentType            `json:"content_type"`
	Recipient   string                 `json:"recipient" binding:"required"`
	ChannelType ChannelType            `json:"channel_type" binding:"required"`
	ChannelID   *uint                  `json:"channel_id"`
	TemplateID  *uint                  `json:"template_id"`
	Source      string                 `json:"source"`
	Priority    Priority               `json:"priority"`
	ScheduledAt *time.Time             `json:"scheduled_at"`
	Metadata    map[string]interface{} `json:"metadata"`
	Variables   map[string]interface{} `json:"variables"`
	Sync        bool                   `json:"sync"`
}

// BatchDeleteRequest 批量删除消息请求
type BatchDeleteRequest struct {
	MessageIDs []string `json:"message_ids" binding:"required"`
}
