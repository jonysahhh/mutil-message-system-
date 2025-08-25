package service

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/routing"

	"gorm.io/gorm"
)

// RoutingService 路由服务
type RoutingService struct {
	routingRepo *repository.RoutingRepository
	engine      *routing.Engine
	db          *gorm.DB
}

// NewRoutingService 创建路由服务
func NewRoutingService(routingRepo *repository.RoutingRepository, db *gorm.DB) *RoutingService {
	service := &RoutingService{
		routingRepo: routingRepo,
		engine:      routing.NewEngine(),
		db:          db,
	}

	// 初始化时加载路由规则
	if err := service.LoadRules(context.Background()); err != nil {
		logger.Error("Failed to load routing rules: %v", err)
	}

	return service
}

// LoadRules 加载路由规则
func (s *RoutingService) LoadRules(ctx context.Context) error {
	rules, err := s.routingRepo.GetEnabledRules(ctx)
	if err != nil {
		return fmt.Errorf("failed to get routing rules: %w", err)
	}

	s.engine.LoadRules(rules)
	return nil
}

// CreateRule 创建路由规则
func (s *RoutingService) CreateRule(ctx context.Context, rule *model.RoutingRule) error {
	// 验证规则
	if err := s.validateRule(rule); err != nil {
		return fmt.Errorf("invalid routing rule: %w", err)
	}

	// 保存到数据库
	if err := s.routingRepo.CreateRule(ctx, rule); err != nil {
		return fmt.Errorf("failed to create routing rule: %w", err)
	}

	// 添加到引擎
	s.engine.AddRule(*rule)

	logger.Info("Created routing rule: %s (ID: %d)", rule.Name, rule.ID)
	return nil
}

// UpdateRule 更新路由规则
func (s *RoutingService) UpdateRule(ctx context.Context, rule *model.RoutingRule) error {
	// 验证规则
	if err := s.validateRule(rule); err != nil {
		return fmt.Errorf("invalid routing rule: %w", err)
	}

	// 更新数据库
	if err := s.routingRepo.UpdateRule(ctx, rule); err != nil {
		return fmt.Errorf("failed to update routing rule: %w", err)
	}

	// 更新引擎
	s.engine.UpdateRule(*rule)

	logger.Info("Updated routing rule: %s (ID: %d)", rule.Name, rule.ID)
	return nil
}

// DeleteRule 删除路由规则
func (s *RoutingService) DeleteRule(ctx context.Context, ruleID uint) error {
	// 检查规则是否存在
	rule, err := s.routingRepo.GetRuleByID(ctx, ruleID)
	if err != nil {
		return fmt.Errorf("failed to get routing rule: %w", err)
	}

	// 删除数据库记录
	if err := s.routingRepo.DeleteRule(ctx, ruleID); err != nil {
		return fmt.Errorf("failed to delete routing rule: %w", err)
	}

	// 从引擎中移除
	s.engine.RemoveRule(ruleID)

	logger.Info("Deleted routing rule: %s (ID: %d)", rule.Name, rule.ID)
	return nil
}

// GetRule 获取路由规则
func (s *RoutingService) GetRule(ctx context.Context, ruleID uint) (*model.RoutingRule, error) {
	return s.routingRepo.GetRuleByID(ctx, ruleID)
}

// GetRules 获取路由规则列表
func (s *RoutingService) GetRules(ctx context.Context, filter *RuleFilter) ([]model.RoutingRule, int64, error) {
	return s.routingRepo.GetRules(ctx, &repository.RuleFilter{
		Name:     filter.Name,
		Enabled:  filter.Enabled,
		Priority: filter.Priority,
		Page:     filter.Page,
		Size:     filter.Size,
	})
}

// EnableRule 启用路由规则
func (s *RoutingService) EnableRule(ctx context.Context, ruleID uint) error {
	rule, err := s.routingRepo.GetRuleByID(ctx, ruleID)
	if err != nil {
		return fmt.Errorf("failed to get routing rule: %w", err)
	}

	rule.Enabled = true
	if err := s.routingRepo.UpdateRule(ctx, rule); err != nil {
		return fmt.Errorf("failed to enable routing rule: %w", err)
	}

	s.engine.UpdateRule(*rule)
	logger.Info("Enabled routing rule: %s (ID: %d)", rule.Name, rule.ID)
	return nil
}

// DisableRule 禁用路由规则
func (s *RoutingService) DisableRule(ctx context.Context, ruleID uint) error {
	rule, err := s.routingRepo.GetRuleByID(ctx, ruleID)
	if err != nil {
		return fmt.Errorf("failed to get routing rule: %w", err)
	}

	rule.Enabled = false
	if err := s.routingRepo.UpdateRule(ctx, rule); err != nil {
		return fmt.Errorf("failed to disable routing rule: %w", err)
	}

	s.engine.UpdateRule(*rule)
	logger.Info("Disabled routing rule: %s (ID: %d)", rule.Name, rule.ID)
	return nil
}

// RouteMessage 路由消息
func (s *RoutingService) RouteMessage(ctx context.Context, message *model.Message) (*routing.RoutingResult, error) {
	result, err := s.engine.Route(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("failed to route message: %w", err)
	}

	// 记录路由结果（可选）
	s.recordRoutingResult(ctx, message, result)

	return result, nil
}

// TestRule 测试路由规则
func (s *RoutingService) TestRule(ctx context.Context, rule *model.RoutingRule, testMessage *model.Message) (*RuleTestResult, error) {
	// 验证规则
	if err := s.validateRule(rule); err != nil {
		return nil, fmt.Errorf("invalid routing rule: %w", err)
	}

	// 测试匹配
	matched := s.engine.TestRule(rule, testMessage)

	result := &RuleTestResult{
		RuleID:   rule.ID,
		RuleName: rule.Name,
		Matched:  matched,
		Message:  testMessage,
		TestedAt: time.Now(),
	}

	if matched {
		// 如果匹配，执行路由逻辑获取结果
		routingResult, err := s.engine.Route(ctx, testMessage)
		if err == nil {
			result.RoutingResult = routingResult
		}
	}

	return result, nil
}

// GetStats 获取路由统计信息
func (s *RoutingService) GetStats(ctx context.Context) (*routing.RoutingStats, error) {
	return s.engine.GetStats(), nil
}

// ReloadRules 重新加载路由规则
func (s *RoutingService) ReloadRules(ctx context.Context) error {
	return s.LoadRules(ctx)
}

// validateRule 验证路由规则
func (s *RoutingService) validateRule(rule *model.RoutingRule) error {
	if rule.Name == "" {
		return fmt.Errorf("rule name is required")
	}

	if rule.Conditions == nil || len(rule.Conditions) == 0 {
		return fmt.Errorf("rule conditions are required")
	}

	if rule.Actions == nil || len(rule.Actions) == 0 {
		return fmt.Errorf("rule actions are required")
	}

	// 验证动作中是否包含渠道
	actions := rule.GetActions()
	if _, exists := actions["channels"]; !exists {
		return fmt.Errorf("rule actions must contain channels")
	}

	return nil
}

// recordRoutingResult 记录路由结果
func (s *RoutingService) recordRoutingResult(ctx context.Context, message *model.Message, result *routing.RoutingResult) {
	// 这里可以记录路由统计信息到数据库或缓存
	// 用于后续的分析和监控
	logger.Debug("Message %d routed to channels %v using rule %s",
		message.ID, result.ChannelIDs, result.RuleName)
}

// RuleFilter 规则过滤条件
type RuleFilter struct {
	Name     string `json:"name"`
	Enabled  *bool  `json:"enabled"`
	Priority *int   `json:"priority"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}

// RuleTestResult 规则测试结果
type RuleTestResult struct {
	RuleID        uint                   `json:"rule_id"`
	RuleName      string                 `json:"rule_name"`
	Matched       bool                   `json:"matched"`
	Message       *model.Message         `json:"message"`
	RoutingResult *routing.RoutingResult `json:"routing_result,omitempty"`
	TestedAt      time.Time              `json:"tested_at"`
}
