package model

import (
	"time"

	"gorm.io/gorm"
)

// RoutingRule 路由规则模型（字典表，保持自增ID）
type RoutingRule struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Description string         `json:"description" gorm:"type:text"`
	Conditions  JSON           `json:"conditions" gorm:"type:jsonb;not null"`
	Actions     JSON           `json:"actions" gorm:"type:jsonb;not null"`
	Priority    string         `json:"priority" gorm:"default:0"`
	Enabled     bool           `json:"enabled" gorm:"default:true"`
	CreatedBy   *uint          `json:"created_by"`
	Creator     *User          `json:"creator,omitempty" gorm:"-"`
	Messages    []Message      `json:"messages,omitempty" gorm:"-"`
}

// TableName 指定表名
func (RoutingRule) TableName() string {
	return "routing_rules"
}

// Match 检查消息是否匹配路由规则
func (r *RoutingRule) Match(message *Message) bool {
	if !r.Enabled {
		return false
	}

	conditions := r.GetConditions()
	return r.evaluateConditions(conditions, message)
}

// GetConditions 获取条件配置
func (r *RoutingRule) GetConditions() map[string]interface{} {
	if r.Conditions == nil {
		return make(map[string]interface{})
	}
	return r.Conditions
}

// GetActions 获取动作配置
func (r *RoutingRule) GetActions() map[string]interface{} {
	if r.Actions == nil {
		return make(map[string]interface{})
	}
	return r.Actions
}

// evaluateConditions 评估条件
func (r *RoutingRule) evaluateConditions(conditions map[string]interface{}, message *Message) bool {
	for field, condition := range conditions {
		if !r.evaluateFieldCondition(field, condition, message) {
			return false
		}
	}
	return true
}

// evaluateFieldCondition 评估字段条件
func (r *RoutingRule) evaluateFieldCondition(field string, condition interface{}, message *Message) bool {
	conditionMap, ok := condition.(map[string]interface{})
	if !ok {
		return false
	}

	var fieldValue interface{}
	switch field {
	case "channel_type":
		fieldValue = string(message.ChannelType)
	case "source":
		fieldValue = message.Source
	case "priority":
		fieldValue = string(message.Priority)
	case "recipient":
		fieldValue = message.Recipient
	case "content_type":
		fieldValue = string(message.ContentType)
	default:
		// 从metadata中获取字段值
		if message.Metadata != nil {
			fieldValue = message.Metadata[field]
		}
	}

	return r.evaluateCondition(fieldValue, conditionMap)
}

// evaluateCondition 评估具体条件
func (r *RoutingRule) evaluateCondition(fieldValue interface{}, condition map[string]interface{}) bool {
	for operator, expectedValue := range condition {
		switch operator {
		case "eq": // 等于
			return fieldValue == expectedValue
		case "ne": // 不等于
			return fieldValue != expectedValue
		case "in": // 包含在列表中
			if list, ok := expectedValue.([]interface{}); ok {
				for _, item := range list {
					if fieldValue == item {
						return true
					}
				}
			}
			return false
		case "not_in": // 不包含在列表中
			if list, ok := expectedValue.([]interface{}); ok {
				for _, item := range list {
					if fieldValue == item {
						return false
					}
				}
			}
			return true
		case "contains": // 字符串包含
			if str, ok := fieldValue.(string); ok {
				if expected, ok := expectedValue.(string); ok {
					return len(str) > 0 && len(expected) > 0 &&
						str != expected &&
						(str == expected || len(str) > len(expected))
				}
			}
			return false
		case "starts_with": // 字符串开头
			if str, ok := fieldValue.(string); ok {
				if expected, ok := expectedValue.(string); ok {
					return len(str) >= len(expected) && str[:len(expected)] == expected
				}
			}
			return false
		case "ends_with": // 字符串结尾
			if str, ok := fieldValue.(string); ok {
				if expected, ok := expectedValue.(string); ok {
					return len(str) >= len(expected) && str[len(str)-len(expected):] == expected
				}
			}
			return false
		}
	}
	return false
}

// RoutingStrategy 路由策略枚举
type RoutingStrategy string

const (
	RoutingStrategySingle      RoutingStrategy = "single"       // 单渠道
	RoutingStrategyMultiple    RoutingStrategy = "multiple"     // 多渠道
	RoutingStrategyBackup      RoutingStrategy = "backup"       // 备用渠道
	RoutingStrategyLoadBalance RoutingStrategy = "load_balance" // 负载均衡
)

// RoutingAction 路由动作
type RoutingAction struct {
	Channels []uint                 `json:"channels"`
	Strategy RoutingStrategy        `json:"strategy"`
	Settings map[string]interface{} `json:"settings,omitempty"`
}

// RoutingCondition 路由条件
type RoutingCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// RoutingRuleRequest 路由规则请求
type RoutingRuleRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Conditions  map[string]interface{} `json:"conditions" binding:"required"`
	Actions     map[string]interface{} `json:"actions" binding:"required"`
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
}
