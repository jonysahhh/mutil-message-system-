package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// TemplateRepository 模板仓库
type TemplateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository 创建模板仓库
func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// Create 创建模板
func (r *TemplateRepository) Create(ctx context.Context, template *model.Template) error {
	return r.db.WithContext(ctx).Create(template).Error
}

// GetByID 根据ID获取模板
func (r *TemplateRepository) GetByID(ctx context.Context, id uint) (*model.Template, error) {
	var template model.Template
	err := r.db.WithContext(ctx).First(&template, id).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// Update 更新模板
func (r *TemplateRepository) Update(ctx context.Context, template *model.Template) error {
	return r.db.WithContext(ctx).Save(template).Error
}

// Delete 删除模板
func (r *TemplateRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Template{}, id).Error
}

// List 获取模板列表
func (r *TemplateRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]*model.Template, int64, error) {
	var templates []*model.Template
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Template{})

	// 应用过滤条件
	for key, value := range filters {
		if value != nil && value != "" {
			switch key {
			case "type":
				query = query.Where("type = ?", value)
			case "status":
				query = query.Where("status = ?", value)
			case "name":
				query = query.Where("name LIKE ?", "%"+value.(string)+"%")
			case "category":
				query = query.Where("category = ?", value)
			}
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取数据
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&templates).Error
	return templates, total, err
}

// GetByType 根据类型获取模板
func (r *TemplateRepository) GetByType(ctx context.Context, templateType model.ChannelType) ([]*model.Template, error) {
	var templates []*model.Template
	err := r.db.WithContext(ctx).Where("type = ? AND status = ?", templateType, model.TemplateStatusActive).Find(&templates).Error
	return templates, err
}

// GetActiveTemplates 获取活跃模板
func (r *TemplateRepository) GetActiveTemplates(ctx context.Context) ([]*model.Template, error) {
	var templates []*model.Template
	err := r.db.WithContext(ctx).Where("status = ?", model.TemplateStatusActive).Find(&templates).Error
	return templates, err
}

// UpdateStatus 更新模板状态
func (r *TemplateRepository) UpdateStatus(ctx context.Context, id uint, status model.TemplateStatus) error {
	return r.db.WithContext(ctx).Model(&model.Template{}).Where("id = ?", id).Update("status", status).Error
}

// Clone 克隆模板
func (r *TemplateRepository) Clone(ctx context.Context, id uint, newName string) (*model.Template, error) {
	// 获取原模板
	original, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 创建新模板
	newTemplate := &model.Template{
		Name:        newName,
		Type:        original.Type,
		Subject:     original.Subject,
		Content:     original.Content,
		Variables:   original.Variables,
		Settings:    original.Settings,
		Status:      model.TemplateStatusDraft,
		Description: original.Description + " (克隆)",
	}

	err = r.Create(ctx, newTemplate)
	if err != nil {
		return nil, err
	}

	return newTemplate, nil
}
