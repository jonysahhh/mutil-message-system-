package model

import (
	"time"
)

// SystemConfig 系统配置
type SystemConfig struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Key         string     `json:"key" gorm:"uniqueIndex;not null"`
	Value       string     `json:"value" gorm:"not null"`
	Type        ConfigType `json:"type" gorm:"not null"`
	Category    string     `json:"category" gorm:"not null"`
	Description string     `json:"description"`
	IsPublic    bool       `json:"is_public" gorm:"default:false"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName 返回表名
func (SystemConfig) TableName() string {
	return "system_configs"
}

// GetStringValue 获取字符串值
func (c *SystemConfig) GetStringValue() string {
	return c.Value
}

// GetIntValue 获取整数值
func (c *SystemConfig) GetIntValue() int {
	// 这里可以添加字符串到整数的转换逻辑
	return 0
}

// GetFloatValue 获取浮点数值
func (c *SystemConfig) GetFloatValue() float64 {
	// 这里可以添加字符串到浮点数的转换逻辑
	return 0.0
}

// GetBoolValue 获取布尔值
func (c *SystemConfig) GetBoolValue() bool {
	// 这里可以添加字符串到布尔值的转换逻辑
	return false
}

// GetJSONValue 获取JSON值
func (c *SystemConfig) GetJSONValue() interface{} {
	// 这里可以添加JSON解析逻辑
	return nil
}

// IsValid 检查配置是否有效
func (c *SystemConfig) IsValid() bool {
	return c.Key != "" && c.Value != "" && c.Type != ""
}

// ConfigCategory 配置分类常量
const (
	ConfigCategorySystem     = "system"
	ConfigCategoryDatabase   = "database"
	ConfigCategoryRedis      = "redis"
	ConfigCategoryEmail      = "email"
	ConfigCategorySMS        = "sms"
	ConfigCategoryWebhook    = "webhook"
	ConfigCategoryQueue      = "queue"
	ConfigCategoryMonitoring = "monitoring"
	ConfigCategorySecurity   = "security"
)
