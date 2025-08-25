package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// RoutingRepository 路由规则仓库
type RoutingRepository struct {
	db        *gorm.DB
	preloader *PreloadHelper
}

// NewRoutingRepository 创建路由规则仓库
func NewRoutingRepository(db *gorm.DB) *RoutingRepository {
	return &RoutingRepository{
		db:        db,
		preloader: NewPreloadHelper(db),
	}
}

// RuleFilter 路由规则过滤器
type RuleFilter struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Enabled  *bool  `json:"enabled"`
	Priority *int   `json:"priority"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}

// CreateRule 创建路由规则
func (r *RoutingRepository) CreateRule(ctx context.Context, rule *model.RoutingRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

// UpdateRule 更新路由规则
func (r *RoutingRepository) UpdateRule(ctx context.Context, rule *model.RoutingRule) error {
	return r.db.WithContext(ctx).Save(rule).Error
}

// DeleteRule 删除路由规则
func (r *RoutingRepository) DeleteRule(ctx context.Context, ruleID uint) error {
	return r.db.WithContext(ctx).Delete(&model.RoutingRule{}, ruleID).Error
}

// GetRuleByID 根据ID获取路由规则
func (r *RoutingRepository) GetRuleByID(ctx context.Context, ruleID uint) (*model.RoutingRule, error) {
	var rule model.RoutingRule
	err := r.db.WithContext(ctx).First(&rule, ruleID).Error
	if err != nil {
		return nil, err
	}

	// 手动加载创建者
	if err := r.preloader.LoadUserCreator(ctx, rule.CreatedBy, &rule.Creator); err != nil {
		return nil, err
	}

	return &rule, nil
}

// GetAllRules 获取所有路由规则
func (r *RoutingRepository) GetAllRules(ctx context.Context) ([]model.RoutingRule, error) {
	var rules []model.RoutingRule
	err := r.db.WithContext(ctx).
		Order("priority DESC, created_at ASC").
		Find(&rules).Error
	if err != nil {
		return nil, err
	}

	// 手动加载创建者
	if err := r.preloader.LoadBatchCreators(ctx, rules); err != nil {
		return nil, err
	}

	return rules, nil
}

// GetRules 获取路由规则列表（带分页和过滤）
func (r *RoutingRepository) GetRules(ctx context.Context, filter *RuleFilter) ([]model.RoutingRule, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.RoutingRule{})

	// 应用过滤条件
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	if filter.Enabled != nil {
		query = query.Where("enabled = ?", *filter.Enabled)
	}

	if filter.Priority != nil {
		query = query.Where("priority = ?", *filter.Priority)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if filter.Page > 0 && filter.Size > 0 {
		offset := (filter.Page - 1) * filter.Size
		query = query.Offset(offset).Limit(filter.Size)
	}

	// 获取数据
	var rules []model.RoutingRule
	err := query.
		Order("priority DESC, created_at ASC").
		Find(&rules).Error
	if err != nil {
		return nil, 0, err
	}

	// 手动加载创建者
	if err := r.preloader.LoadBatchCreators(ctx, rules); err != nil {
		return nil, 0, err
	}

	return rules, total, nil
}

// GetEnabledRules 获取启用的路由规则
func (r *RoutingRepository) GetEnabledRules(ctx context.Context) ([]model.RoutingRule, error) {
	var rules []model.RoutingRule
	err := r.db.WithContext(ctx).
		Where("enabled = ?", true).
		Order("priority DESC, created_at ASC").
		Find(&rules).Error
	return rules, err
}

// GetRulesByPriority 根据优先级范围获取路由规则
func (r *RoutingRepository) GetRulesByPriority(ctx context.Context, minPriority, maxPriority int) ([]model.RoutingRule, error) {
	var rules []model.RoutingRule
	err := r.db.WithContext(ctx).
		Where("priority BETWEEN ? AND ?", minPriority, maxPriority).
		Where("enabled = ?", true).
		Order("priority DESC, created_at ASC").
		Find(&rules).Error
	return rules, err
}

// UpdateRulePriority 更新路由规则优先级
func (r *RoutingRepository) UpdateRulePriority(ctx context.Context, ruleID uint, priority int) error {
	return r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Where("id = ?", ruleID).
		Update("priority", priority).Error
}

// BatchUpdateRuleStatus 批量更新路由规则状态
func (r *RoutingRepository) BatchUpdateRuleStatus(ctx context.Context, ruleIDs []uint, enabled bool) error {
	return r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Where("id IN ?", ruleIDs).
		Update("enabled", enabled).Error
}

// GetRuleStats 获取路由规则统计信息
func (r *RoutingRepository) GetRuleStats(ctx context.Context) (*RuleStats, error) {
	var stats RuleStats

	// 总规则数
	if err := r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Count(&stats.TotalRules).Error; err != nil {
		return nil, err
	}

	// 启用的规则数
	if err := r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Where("enabled = ?", true).
		Count(&stats.EnabledRules).Error; err != nil {
		return nil, err
	}

	// 禁用的规则数
	stats.DisabledRules = stats.TotalRules - stats.EnabledRules

	// 按优先级分组统计
	var priorityStats []PriorityStats
	if err := r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Select("priority, COUNT(*) as count").
		Group("priority").
		Order("priority DESC").
		Find(&priorityStats).Error; err != nil {
		return nil, err
	}
	stats.PriorityStats = priorityStats

	return &stats, nil
}

// SearchRules 搜索路由规则
func (r *RoutingRepository) SearchRules(ctx context.Context, keyword string, limit int) ([]model.RoutingRule, error) {
	var rules []model.RoutingRule
	query := r.db.WithContext(ctx).
		Where("name ILIKE ? OR description ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.
		Order("priority DESC, created_at ASC").
		Find(&rules).Error
	if err != nil {
		return nil, err
	}

	// 手动加载创建者
	if err := r.preloader.LoadBatchCreators(ctx, rules); err != nil {
		return nil, err
	}

	return rules, nil
}

// GetRulesByCreator 根据创建者获取路由规则
func (r *RoutingRepository) GetRulesByCreator(ctx context.Context, creatorID uint) ([]model.RoutingRule, error) {
	var rules []model.RoutingRule
	err := r.db.WithContext(ctx).
		Where("created_by = ?", creatorID).
		Order("created_at DESC").
		Find(&rules).Error
	if err != nil {
		return nil, err
	}

	// 手动加载创建者
	if err := r.preloader.LoadBatchCreators(ctx, rules); err != nil {
		return nil, err
	}

	return rules, nil
}

// CheckRuleNameExists 检查规则名称是否存在
func (r *RoutingRepository) CheckRuleNameExists(ctx context.Context, name string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Where("name = ?", name)

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}

// GetMaxPriority 获取最大优先级
func (r *RoutingRepository) GetMaxPriority(ctx context.Context) (int, error) {
	var maxPriority int
	err := r.db.WithContext(ctx).
		Model(&model.RoutingRule{}).
		Select("COALESCE(MAX(priority), 0)").
		Scan(&maxPriority).Error
	return maxPriority, err
}

// RuleStats 规则统计信息
type RuleStats struct {
	TotalRules    int64           `json:"total_rules"`
	EnabledRules  int64           `json:"enabled_rules"`
	DisabledRules int64           `json:"disabled_rules"`
	PriorityStats []PriorityStats `json:"priority_stats"`
}

// PriorityStats 优先级统计信息
type PriorityStats struct {
	Priority int   `json:"priority"`
	Count    int64 `json:"count"`
}
