package routing

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
)

// Engine 路由引擎
type Engine struct {
	rules      []model.RoutingRule
	rulesMutex sync.RWMutex
	matcher    *RuleMatcher
}

// NewEngine 创建路由引擎
func NewEngine() *Engine {
	return &Engine{
		rules:   make([]model.RoutingRule, 0),
		matcher: NewRuleMatcher(),
	}
}

// LoadRules 加载路由规则
func (e *Engine) LoadRules(rules []model.RoutingRule) {
	e.rulesMutex.Lock()
	defer e.rulesMutex.Unlock()

	// 按优先级排序（优先级高的在前）
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Priority > rules[j].Priority
	})

	e.rules = rules
	logger.Info("Loaded %d routing rules", len(rules))
}

// AddRule 添加路由规则
func (e *Engine) AddRule(rule model.RoutingRule) {
	e.rulesMutex.Lock()
	defer e.rulesMutex.Unlock()

	e.rules = append(e.rules, rule)

	// 重新排序
	sort.Slice(e.rules, func(i, j int) bool {
		return e.rules[i].Priority > e.rules[j].Priority
	})

	logger.Info("Added routing rule: %s (priority: %d)", rule.Name, rule.Priority)
}

// RemoveRule 移除路由规则
func (e *Engine) RemoveRule(ruleID uint) {
	e.rulesMutex.Lock()
	defer e.rulesMutex.Unlock()

	for i, rule := range e.rules {
		if rule.ID == ruleID {
			e.rules = append(e.rules[:i], e.rules[i+1:]...)
			logger.Info("Removed routing rule: %s", rule.Name)
			break
		}
	}
}

// UpdateRule 更新路由规则
func (e *Engine) UpdateRule(updatedRule model.RoutingRule) {
	e.rulesMutex.Lock()
	defer e.rulesMutex.Unlock()

	for i, rule := range e.rules {
		if rule.ID == updatedRule.ID {
			e.rules[i] = updatedRule

			// 重新排序
			sort.Slice(e.rules, func(i, j int) bool {
				return e.rules[i].Priority > e.rules[j].Priority
			})

			logger.Info("Updated routing rule: %s", updatedRule.Name)
			break
		}
	}
}

// Route 路由消息
func (e *Engine) Route(ctx context.Context, message *model.Message) (*RoutingResult, error) {
	e.rulesMutex.RLock()
	defer e.rulesMutex.RUnlock()

	logger.Debug("Routing message: %s, channel_type: %s, source: %s",
		message.ID, message.ChannelType, message.Source)

	// 遍历规则，找到第一个匹配的规则
	for _, rule := range e.rules {
		if !rule.Enabled {
			continue
		}

		if e.matcher.Match(&rule, message) {
			logger.Info("Message %s matched rule: %s", message.ID, rule.Name)

			result, err := e.executeRule(ctx, &rule, message)
			if err != nil {
				logger.Error("Failed to execute routing rule %s: %v", rule.Name, err)
				continue
			}

			// 更新消息的路由规则ID
			message.RoutingRuleID = &rule.ID

			return result, nil
		}
	}

	// 没有匹配的规则，使用默认路由
	logger.Warn("No routing rule matched for message: %s, using default routing", message.ID)
	return e.defaultRoute(ctx, message)
}

// executeRule 执行路由规则
func (e *Engine) executeRule(ctx context.Context, rule *model.RoutingRule, message *model.Message) (*RoutingResult, error) {
	actions := rule.GetActions()

	// 解析路由动作
	channelsInterface, exists := actions["channels"]
	if !exists {
		return nil, fmt.Errorf("no channels specified in rule actions")
	}

	channels, ok := channelsInterface.([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid channels format in rule actions")
	}

	var channelIDs []uint
	for _, ch := range channels {
		if channelID, ok := ch.(float64); ok {
			channelIDs = append(channelIDs, uint(channelID))
		}
	}

	if len(channelIDs) == 0 {
		return nil, fmt.Errorf("no valid channels found in rule actions")
	}

	// 获取路由策略
	strategyInterface, exists := actions["strategy"]
	strategy := model.RoutingStrategySingle // 默认策略
	if exists {
		if strategyStr, ok := strategyInterface.(string); ok {
			strategy = model.RoutingStrategy(strategyStr)
		}
	}

	// 获取设置
	settings := make(map[string]interface{})
	if settingsInterface, exists := actions["settings"]; exists {
		if settingsMap, ok := settingsInterface.(map[string]interface{}); ok {
			settings = settingsMap
		}
	}

	return &RoutingResult{
		RuleID:     rule.ID,
		RuleName:   rule.Name,
		ChannelIDs: channelIDs,
		Strategy:   strategy,
		Settings:   settings,
	}, nil
}

// defaultRoute 默认路由
func (e *Engine) defaultRoute(ctx context.Context, message *model.Message) (*RoutingResult, error) {
	// 根据消息的渠道类型进行默认路由
	// 这里应该从配置或数据库中获取默认渠道
	var channelIDs []uint

	switch message.ChannelType {
	case model.ChannelTypeEmail:
		channelIDs = []uint{1} // 默认邮件渠道ID
	case model.ChannelTypeSMS:
		channelIDs = []uint{2} // 默认短信渠道ID
	case model.ChannelTypePush:
		channelIDs = []uint{3} // 默认推送渠道ID
	case model.ChannelTypeWebhook:
		channelIDs = []uint{4} // 默认Webhook渠道ID
	default:
		return nil, fmt.Errorf("unsupported channel type: %s", message.ChannelType)
	}

	return &RoutingResult{
		RuleID:     0, // 默认路由没有规则ID
		RuleName:   "default_route",
		ChannelIDs: channelIDs,
		Strategy:   model.RoutingStrategySingle,
		Settings:   make(map[string]interface{}),
	}, nil
}

// GetRules 获取所有路由规则
func (e *Engine) GetRules() []model.RoutingRule {
	e.rulesMutex.RLock()
	defer e.rulesMutex.RUnlock()

	// 返回副本以避免并发修改
	rules := make([]model.RoutingRule, len(e.rules))
	copy(rules, e.rules)
	return rules
}

// GetRuleByID 根据ID获取路由规则
func (e *Engine) GetRuleByID(ruleID uint) (*model.RoutingRule, bool) {
	e.rulesMutex.RLock()
	defer e.rulesMutex.RUnlock()

	for _, rule := range e.rules {
		if rule.ID == ruleID {
			return &rule, true
		}
	}
	return nil, false
}

// TestRule 测试路由规则
func (e *Engine) TestRule(rule *model.RoutingRule, message *model.Message) bool {
	return e.matcher.Match(rule, message)
}

// GetStats 获取路由统计信息
func (e *Engine) GetStats() *RoutingStats {
	e.rulesMutex.RLock()
	defer e.rulesMutex.RUnlock()

	stats := &RoutingStats{
		TotalRules:   len(e.rules),
		EnabledRules: 0,
		RuleStats:    make([]RuleStats, 0),
	}

	for _, rule := range e.rules {
		if rule.Enabled {
			stats.EnabledRules++
		}

		ruleStats := RuleStats{
			RuleID:   rule.ID,
			RuleName: rule.Name,
			Priority: rule.Priority,
			Enabled:  rule.Enabled,
			// 这里应该从数据库或缓存中获取实际的统计数据
			MatchCount: 0,
			LastMatch:  nil,
		}
		stats.RuleStats = append(stats.RuleStats, ruleStats)
	}

	return stats
}

// RoutingResult 路由结果
type RoutingResult struct {
	RuleID     uint                   `json:"rule_id"`
	RuleName   string                 `json:"rule_name"`
	ChannelIDs []uint                 `json:"channel_ids"`
	Strategy   model.RoutingStrategy  `json:"strategy"`
	Settings   map[string]interface{} `json:"settings"`
}

// RoutingStats 路由统计信息
type RoutingStats struct {
	TotalRules   int         `json:"total_rules"`
	EnabledRules int         `json:"enabled_rules"`
	RuleStats    []RuleStats `json:"rule_stats"`
}

// RuleStats 规则统计信息
type RuleStats struct {
	RuleID     uint       `json:"rule_id"`
	RuleName   string     `json:"rule_name"`
	Priority   string     `json:"priority"`
	Enabled    bool       `json:"enabled"`
	MatchCount int64      `json:"match_count"`
	LastMatch  *time.Time `json:"last_match"`
}
