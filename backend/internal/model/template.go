package model

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Template 消息模板模型（字典表，保持自增ID）
type Template struct {
	ID          uint              `json:"id" gorm:"primaryKey"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   gorm.DeletedAt    `json:"-" gorm:"index"`
	Name        string            `json:"name" gorm:"size:100;not null"`
	Type        ChannelType       `json:"type" gorm:"size:20;not null"`
	Subject     string            `json:"subject" gorm:"size:255"`
	Content     string            `json:"content" gorm:"type:text;not null"`
	Variables   TemplateVariables `json:"variables" gorm:"type:jsonb;serializer:json"`
	Settings    JSON              `json:"settings" gorm:"type:jsonb"`
	Version     int               `json:"version" gorm:"default:1"`
	Category    string            `json:"category" gorm:"size:20;not null"`
	Status      TemplateStatus    `json:"status" gorm:"size:20;default:draft"`
	Description string            `json:"description" gorm:"size:255"`
	CreatedBy   *uint             `json:"created_by"`
	Creator     *User             `json:"creator,omitempty" gorm:"-"`
	Messages    []Message         `json:"messages,omitempty" gorm:"-"`
}

// TableName 指定表名
func (Template) TableName() string {
	return "templates"
}

// GetVariables 获取模板变量
func (t *Template) GetVariables() TemplateVariables {
	if t.Variables == nil {
		return make(TemplateVariables, 0)
	}
	return t.Variables
}

// GetVariablesMap 获取模板变量的映射格式（用于向后兼容）
func (t *Template) GetVariablesMap() map[string]interface{} {
	result := make(map[string]interface{})
	for _, variable := range t.Variables {
		result[variable.Key] = map[string]interface{}{
			"value":   variable.Value,
			"example": variable.Example,
		}
	}
	return result
}

// GetVariableByKey 根据键名获取变量
func (t *Template) GetVariableByKey(key string) *TemplateVariable {
	for _, variable := range t.Variables {
		if variable.Key == key {
			return &variable
		}
	}
	return nil
}

// GetSettings 获取模板设置
func (t *Template) GetSettings() map[string]interface{} {
	if t.Settings == nil {
		return make(map[string]interface{})
	}
	return t.Settings
}

// IsActive 检查模板是否激活
func (t *Template) IsActive() bool {
	return t.Status == "active"
}

// Render 渲染模板内容
func (t *Template) Render(variables map[string]interface{}) (string, string, error) {
	// 这里应该使用模板引擎来渲染内容
	// 暂时返回原始内容，实际实现在template包中
	return t.Subject, t.Content, nil
}

// TemplateVariable 模板变量定义
type TemplateVariable struct {
	Key     string `json:"key" binding:"required"`     // 变量键名，如 ".order_id"
	Value   string `json:"value" binding:"required"`   // 变量描述，如 "订单id"
	Example string `json:"example" binding:"required"` // 示例值，如 "ORD20241212001"
}

// TemplateVariables 模板变量列表类型
type TemplateVariables []TemplateVariable

// ToMap 将变量列表转换为映射格式
func (tv TemplateVariables) ToMap() map[string]interface{} {
	result := make(map[string]interface{})
	for _, variable := range tv {
		result[variable.Key] = variable.Example
	}
	return result
}

// ToDetailMap 将变量列表转换为详细映射格式
func (tv TemplateVariables) ToDetailMap() map[string]interface{} {
	result := make(map[string]interface{})
	for _, variable := range tv {
		result[variable.Key] = map[string]interface{}{
			"value":   variable.Value,
			"example": variable.Example,
		}
	}
	return result
}

// GetByKey 根据键名获取变量
func (tv TemplateVariables) GetByKey(key string) *TemplateVariable {
	for _, variable := range tv {
		if variable.Key == key {
			return &variable
		}
	}
	return nil
}

// Keys 获取所有变量键名
func (tv TemplateVariables) Keys() []string {
	keys := make([]string, len(tv))
	for i, variable := range tv {
		keys[i] = variable.Key
	}
	return keys
}

// Validate 验证变量列表
func (tv TemplateVariables) Validate() error {
	keyMap := make(map[string]bool)
	for _, variable := range tv {
		if variable.Key == "" {
			return fmt.Errorf("variable key cannot be empty")
		}
		if variable.Value == "" {
			return fmt.Errorf("variable value cannot be empty for key: %s", variable.Key)
		}
		if variable.Example == "" {
			return fmt.Errorf("variable example cannot be empty for key: %s", variable.Key)
		}
		if keyMap[variable.Key] {
			return fmt.Errorf("duplicate variable key: %s", variable.Key)
		}
		keyMap[variable.Key] = true
	}
	return nil
}

// TemplateRequest 模板请求
type TemplateRequest struct {
	Name      string            `json:"name" binding:"required"`
	Type      ChannelType       `json:"type" binding:"required"`
	Subject   string            `json:"subject"`
	Content   string            `json:"content" binding:"required"`
	Variables TemplateVariables `json:"variables"`
	Settings  JSON              `json:"settings"`
	Status    TemplateStatus    `json:"status"`
	Category  string            `json:"category"`
}

// TemplatePreviewRequest 模板预览请求
type TemplatePreviewRequest struct {
	Subject   string                 `json:"subject"`
	Content   string                 `json:"content" binding:"required"`
	Variables map[string]interface{} `json:"variables"`
}

// TemplatePreviewResponse 模板预览响应
type TemplatePreviewResponse struct {
	Subject string `json:"subject"`
	Content string `json:"content"`
}
