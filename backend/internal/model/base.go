package model

// Status 状态枚举
type Status string

const (
	StatusActive    Status = "active"
	StatusInactive  Status = "inactive"
	StatusSuspended Status = "suspended"
)

// MessageStatus 消息状态枚举
type MessageStatus string

const (
	MessageStatusPending    MessageStatus = "pending"
	MessageStatusProcessing MessageStatus = "processing"
	MessageStatusSuccess    MessageStatus = "success"
	MessageStatusFailed     MessageStatus = "failed"
	MessageStatusCancelled  MessageStatus = "cancelled"
)

// ChannelType 渠道类型枚举
type ChannelType string

const (
	ChannelTypeEmail    ChannelType = "email"
	ChannelTypeSMS      ChannelType = "sms"
	ChannelTypePush     ChannelType = "push"
	ChannelTypeWebhook  ChannelType = "webhook"
	ChannelTypeDatabase ChannelType = "database"
	ChannelTypeFile     ChannelType = "file"
)

// ChannelStatus 渠道状态枚举
type ChannelStatus string

const (
	ChannelStatusSuccess ChannelStatus = "success"
	ChannelStatusWarning ChannelStatus = "warning"
	ChannelStatusError   ChannelStatus = "error"
	ChannelStatusUnknown ChannelStatus = "unknown"
)

// Priority 优先级枚举
type Priority string

const (
	PriorityLow     Priority = "low"
	PriorityMedium  Priority = "medium"
	PriorityHigh    Priority = "high"
	PriorityUrgent  Priority = "urgent"
	PriorityDefault Priority = "default"
)

// ContentType 内容类型枚举
type ContentType string

const (
	ContentTypeText ContentType = "text"
	ContentTypeHTML ContentType = "html"
	ContentTypeJSON ContentType = "json"
)

// TemplateStatus 模板状态枚举
type TemplateStatus string

const (
	TemplateStatusDraft    TemplateStatus = "draft"
	TemplateStatusActive   TemplateStatus = "active"
	TemplateStatusArchived TemplateStatus = "archived"
)

// TemplateCategory 模板分类枚举
type TemplateCategory string

const (
	TemplateCategoryUser      TemplateCategory = "user"
	TemplateCategoryOrder     TemplateCategory = "order"
	TemplateCategorySystem    TemplateCategory = "system"
	TemplateCategoryMarketing TemplateCategory = "marketing"
)

// SendRecordStatus 发送记录状态枚举
type SendRecordStatus string

const (
	SendRecordStatusSuccess   SendRecordStatus = "success"
	SendRecordStatusFailed    SendRecordStatus = "failed"
	SendRecordStatusTimeout   SendRecordStatus = "timeout"
	SendRecordStatusCancelled SendRecordStatus = "cancelled"
)

// ConfigType 配置类型枚举
type ConfigType string

const (
	ConfigTypeString  ConfigType = "string"
	ConfigTypeNumber  ConfigType = "number"
	ConfigTypeBoolean ConfigType = "boolean"
	ConfigTypeInt     ConfigType = "int"
	ConfigTypeFloat   ConfigType = "float"
	ConfigTypeBool    ConfigType = "bool"
	ConfigTypeJSON    ConfigType = "json"
)
