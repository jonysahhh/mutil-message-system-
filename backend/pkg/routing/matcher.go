package routing

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
)

// RuleMatcher 规则匹配器
type RuleMatcher struct {
	regexCache map[string]*regexp.Regexp
}

// NewRuleMatcher 创建规则匹配器
func NewRuleMatcher() *RuleMatcher {
	return &RuleMatcher{
		regexCache: make(map[string]*regexp.Regexp),
	}
}

// Match 匹配规则
func (m *RuleMatcher) Match(rule *model.RoutingRule, message *model.Message) bool {
	if !rule.Enabled {
		return false
	}

	conditions := rule.GetConditions()
	return m.evaluateConditions(conditions, message)
}

// evaluateConditions 评估条件
func (m *RuleMatcher) evaluateConditions(conditions map[string]interface{}, message *model.Message) bool {
	// 如果没有条件，默认匹配
	if len(conditions) == 0 {
		return true
	}

	// 检查是否有逻辑操作符
	if andConditions, exists := conditions["$and"]; exists {
		return m.evaluateAndConditions(andConditions, message)
	}

	if orConditions, exists := conditions["$or"]; exists {
		return m.evaluateOrConditions(orConditions, message)
	}

	// 默认为AND逻辑
	for field, condition := range conditions {
		if !m.evaluateFieldCondition(field, condition, message) {
			return false
		}
	}

	return true
}

// evaluateAndConditions 评估AND条件
func (m *RuleMatcher) evaluateAndConditions(andConditions interface{}, message *model.Message) bool {
	conditions, ok := andConditions.([]interface{})
	if !ok {
		logger.Error("Invalid $and conditions format")
		return false
	}

	for _, condition := range conditions {
		conditionMap, ok := condition.(map[string]interface{})
		if !ok {
			logger.Error("Invalid condition format in $and")
			return false
		}

		if !m.evaluateConditions(conditionMap, message) {
			return false
		}
	}

	return true
}

// evaluateOrConditions 评估OR条件
func (m *RuleMatcher) evaluateOrConditions(orConditions interface{}, message *model.Message) bool {
	conditions, ok := orConditions.([]interface{})
	if !ok {
		logger.Error("Invalid $or conditions format")
		return false
	}

	for _, condition := range conditions {
		conditionMap, ok := condition.(map[string]interface{})
		if !ok {
			logger.Error("Invalid condition format in $or")
			continue
		}

		if m.evaluateConditions(conditionMap, message) {
			return true
		}
	}

	return false
}

// evaluateFieldCondition 评估字段条件
func (m *RuleMatcher) evaluateFieldCondition(field string, condition interface{}, message *model.Message) bool {
	fieldValue := m.getFieldValue(field, message)
	
	conditionMap, ok := condition.(map[string]interface{})
	if !ok {
		// 如果不是map，则认为是等值比较
		return m.compareValues(fieldValue, condition, "eq")
	}

	// 遍历条件操作符
	for operator, expectedValue := range conditionMap {
		if !m.compareValues(fieldValue, expectedValue, operator) {
			return false
		}
	}

	return true
}

// getFieldValue 获取字段值
func (m *RuleMatcher) getFieldValue(field string, message *model.Message) interface{} {
	switch field {
	case "channel_type":
		return string(message.ChannelType)
	case "source":
		return message.Source
	case "priority":
		return string(message.Priority)
	case "recipient":
		return message.Recipient
	case "content_type":
		return string(message.ContentType)
	case "title":
		return message.Title
	case "content":
		return message.Content
	case "status":
		return string(message.Status)
	case "retry_count":
		return message.RetryCount
	case "created_at":
		return message.CreatedAt
	case "updated_at":
		return message.UpdatedAt
	default:
		// 从metadata中获取字段值
		if message.Metadata != nil {
			if value, exists := message.Metadata[field]; exists {
				return value
			}
		}
		// 支持嵌套字段，如 metadata.user_id
		if strings.Contains(field, ".") {
			return m.getNestedFieldValue(field, message)
		}
		return nil
	}
}

// getNestedFieldValue 获取嵌套字段值
func (m *RuleMatcher) getNestedFieldValue(field string, message *model.Message) interface{} {
	parts := strings.Split(field, ".")
	if len(parts) < 2 {
		return nil
	}

	var current interface{}
	switch parts[0] {
	case "metadata":
		current = message.Metadata
	default:
		return nil
	}

	// 遍历嵌套路径
	for i := 1; i < len(parts); i++ {
		if current == nil {
			return nil
		}

		currentMap, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}

		current = currentMap[parts[i]]
	}

	return current
}

// compareValues 比较值
func (m *RuleMatcher) compareValues(fieldValue, expectedValue interface{}, operator string) bool {
	switch operator {
	case "eq", "$eq":
		return m.equals(fieldValue, expectedValue)
	case "ne", "$ne":
		return !m.equals(fieldValue, expectedValue)
	case "in", "$in":
		return m.in(fieldValue, expectedValue)
	case "nin", "$nin":
		return !m.in(fieldValue, expectedValue)
	case "gt", "$gt":
		return m.greaterThan(fieldValue, expectedValue)
	case "gte", "$gte":
		return m.greaterThanOrEqual(fieldValue, expectedValue)
	case "lt", "$lt":
		return m.lessThan(fieldValue, expectedValue)
	case "lte", "$lte":
		return m.lessThanOrEqual(fieldValue, expectedValue)
	case "contains", "$contains":
		return m.contains(fieldValue, expectedValue)
	case "starts_with", "$starts_with":
		return m.startsWith(fieldValue, expectedValue)
	case "ends_with", "$ends_with":
		return m.endsWith(fieldValue, expectedValue)
	case "regex", "$regex":
		return m.regex(fieldValue, expectedValue)
	case "exists", "$exists":
		return m.exists(fieldValue, expectedValue)
	default:
		logger.Warn("Unknown operator: %s", operator)
		return false
	}
}

// equals 等于比较
func (m *RuleMatcher) equals(fieldValue, expectedValue interface{}) bool {
	return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", expectedValue)
}

// in 包含在列表中
func (m *RuleMatcher) in(fieldValue, expectedValue interface{}) bool {
	list, ok := expectedValue.([]interface{})
	if !ok {
		return false
	}

	fieldStr := fmt.Sprintf("%v", fieldValue)
	for _, item := range list {
		if fieldStr == fmt.Sprintf("%v", item) {
			return true
		}
	}
	return false
}

// greaterThan 大于比较
func (m *RuleMatcher) greaterThan(fieldValue, expectedValue interface{}) bool {
	fieldNum, expectedNum, ok := m.convertToNumbers(fieldValue, expectedValue)
	if !ok {
		return false
	}
	return fieldNum > expectedNum
}

// greaterThanOrEqual 大于等于比较
func (m *RuleMatcher) greaterThanOrEqual(fieldValue, expectedValue interface{}) bool {
	fieldNum, expectedNum, ok := m.convertToNumbers(fieldValue, expectedValue)
	if !ok {
		return false
	}
	return fieldNum >= expectedNum
}

// lessThan 小于比较
func (m *RuleMatcher) lessThan(fieldValue, expectedValue interface{}) bool {
	fieldNum, expectedNum, ok := m.convertToNumbers(fieldValue, expectedValue)
	if !ok {
		return false
	}
	return fieldNum < expectedNum
}

// lessThanOrEqual 小于等于比较
func (m *RuleMatcher) lessThanOrEqual(fieldValue, expectedValue interface{}) bool {
	fieldNum, expectedNum, ok := m.convertToNumbers(fieldValue, expectedValue)
	if !ok {
		return false
	}
	return fieldNum <= expectedNum
}

// contains 包含比较
func (m *RuleMatcher) contains(fieldValue, expectedValue interface{}) bool {
	fieldStr := fmt.Sprintf("%v", fieldValue)
	expectedStr := fmt.Sprintf("%v", expectedValue)
	return strings.Contains(fieldStr, expectedStr)
}

// startsWith 开头比较
func (m *RuleMatcher) startsWith(fieldValue, expectedValue interface{}) bool {
	fieldStr := fmt.Sprintf("%v", fieldValue)
	expectedStr := fmt.Sprintf("%v", expectedValue)
	return strings.HasPrefix(fieldStr, expectedStr)
}

// endsWith 结尾比较
func (m *RuleMatcher) endsWith(fieldValue, expectedValue interface{}) bool {
	fieldStr := fmt.Sprintf("%v", fieldValue)
	expectedStr := fmt.Sprintf("%v", expectedValue)
	return strings.HasSuffix(fieldStr, expectedStr)
}

// regex 正则表达式比较
func (m *RuleMatcher) regex(fieldValue, expectedValue interface{}) bool {
	fieldStr := fmt.Sprintf("%v", fieldValue)
	pattern := fmt.Sprintf("%v", expectedValue)

	// 使用缓存的正则表达式
	regex, exists := m.regexCache[pattern]
	if !exists {
		var err error
		regex, err = regexp.Compile(pattern)
		if err != nil {
			logger.Error("Invalid regex pattern: %s, error: %v", pattern, err)
			return false
		}
		m.regexCache[pattern] = regex
	}

	return regex.MatchString(fieldStr)
}

// exists 存在性检查
func (m *RuleMatcher) exists(fieldValue, expectedValue interface{}) bool {
	expected, ok := expectedValue.(bool)
	if !ok {
		return false
	}

	exists := fieldValue != nil
	return exists == expected
}

// convertToNumbers 转换为数字
func (m *RuleMatcher) convertToNumbers(fieldValue, expectedValue interface{}) (float64, float64, bool) {
	fieldNum, err1 := m.toFloat64(fieldValue)
	expectedNum, err2 := m.toFloat64(expectedValue)
	return fieldNum, expectedNum, err1 == nil && err2 == nil
}

// toFloat64 转换为float64
func (m *RuleMatcher) toFloat64(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	case time.Time:
		return float64(v.Unix()), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", value)
	}
}
