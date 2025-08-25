package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// ConfigRepository 配置仓库
type ConfigRepository struct {
	db *gorm.DB
}

// NewConfigRepository 创建配置仓库
func NewConfigRepository(db *gorm.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

// Create 创建配置
func (r *ConfigRepository) CreateConfig(ctx context.Context, config *model.SystemConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

// GetByKey 根据键获取配置
func (r *ConfigRepository) GetByKey(ctx context.Context, key string) (*model.SystemConfig, error) {
	var config model.SystemConfig
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// Update 更新配置
func (r *ConfigRepository) UpdateConfig(ctx context.Context, config *model.SystemConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

// Delete 删除配置
func (r *ConfigRepository) Delete(ctx context.Context, key string) error {
	return r.db.WithContext(ctx).Where("key = ?", key).Delete(&model.SystemConfig{}).Error
}

// GetConfigs 获取配置列表
func (r *ConfigRepository) GetConfigs(ctx context.Context, filter *ConfigFilter) ([]model.SystemConfig, int64, error) {
	var configs []model.SystemConfig
	var total int64

	query := r.db.WithContext(ctx).Model(&model.SystemConfig{})

	// 应用过滤条件
	if filter != nil {
		if filter.Category != "" {
			query = query.Where("category = ?", filter.Category)
		}
		if filter.Type != "" {
			query = query.Where("type = ?", filter.Type)
		}
		if filter.Key != "" {
			query = query.Where("key LIKE ?", "%"+filter.Key+"%")
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if filter != nil && filter.Page > 0 && filter.Size > 0 {
		offset := (filter.Page - 1) * filter.Size
		query = query.Offset(offset).Limit(filter.Size)
	}

	// 获取数据
	err := query.Order("category, key").Find(&configs).Error
	return configs, total, err
}

// GetByCategory 根据分类获取配置
func (r *ConfigRepository) GetByCategory(ctx context.Context, category string) ([]model.SystemConfig, error) {
	var configs []model.SystemConfig
	err := r.db.WithContext(ctx).Where("category = ?", category).Find(&configs).Error
	return configs, err
}

// ConfigExists 检查配置是否存在
func (r *ConfigRepository) ConfigExists(ctx context.Context, key string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.SystemConfig{}).Where("key = ?", key).Count(&count).Error
	return count > 0, err
}

// ConfigFilter 配置过滤器
type ConfigFilter struct {
	Category string `json:"category"`
	Type     string `json:"type"`
	Key      string `json:"key"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}
