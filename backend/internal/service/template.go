package service

import (
	"context"
	"fmt"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/template"

	"gorm.io/gorm"
)

// TemplateService 模板服务
type TemplateService struct {
	templateRepo *repository.TemplateRepository
	engine       *template.Engine
	db           *gorm.DB
}

// NewTemplateService 创建模板服务
func NewTemplateService(templateRepo *repository.TemplateRepository, db *gorm.DB) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		engine:       template.NewEngine(),
		db:           db,
	}
}

// CreateTemplate 创建模板
func (s *TemplateService) CreateTemplate(ctx context.Context, tmpl *model.Template) error {
	// 验证模板
	if err := s.validateTemplate(tmpl); err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}

	// 验证模板语法
	isHTML := s.isHTMLTemplate(tmpl)
	if err := s.engine.ValidateTemplate(tmpl.Subject, false); err != nil {
		return fmt.Errorf("invalid subject template: %w", err)
	}
	if err := s.engine.ValidateTemplate(tmpl.Content, isHTML); err != nil {
		return fmt.Errorf("invalid content template: %w", err)
	}

	// 保存到数据库
	if err := s.templateRepo.Create(ctx, tmpl); err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	logger.Info("Created template: %s (ID: %d)", tmpl.Name, tmpl.ID)
	return nil
}

// UpdateTemplate 更新模板
func (s *TemplateService) UpdateTemplate(ctx context.Context, tmpl *model.Template) error {
	// 验证模板
	if err := s.validateTemplate(tmpl); err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}

	// 验证模板语法
	isHTML := s.isHTMLTemplate(tmpl)
	if err := s.engine.ValidateTemplate(tmpl.Subject, false); err != nil {
		return fmt.Errorf("invalid subject template: %w", err)
	}
	if err := s.engine.ValidateTemplate(tmpl.Content, isHTML); err != nil {
		return fmt.Errorf("invalid content template: %w", err)
	}
	// 更新数据库
	if err := s.templateRepo.Update(ctx, tmpl); err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	logger.Info("Updated template: %s (ID: %d)", tmpl.Name, tmpl.ID)
	return nil
}

// DeleteTemplate 删除模板
func (s *TemplateService) DeleteTemplate(ctx context.Context, templateID uint) error {
	// 检查模板是否存在
	tmpl, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	// 这里可以添加检查模板是否被使用的逻辑

	// 删除模板
	if err := s.templateRepo.Delete(ctx, templateID); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	logger.Info("Deleted template: %s (ID: %d)", tmpl.Name, tmpl.ID)
	return nil
}

// GetTemplate 获取模板
func (s *TemplateService) GetTemplate(ctx context.Context, templateID uint) (*model.Template, error) {
	return s.templateRepo.GetByID(ctx, templateID)
}

// GetTemplates 获取模板列表
func (s *TemplateService) GetTemplates(ctx context.Context, filter *TemplateFilter) ([]*model.Template, int64, error) {
	if filter == nil {
		filter = &TemplateFilter{Page: 1, Size: 10}
	}

	// 计算偏移量
	offset := (filter.Page - 1) * filter.Size

	// 构建过滤条件
	filters := make(map[string]interface{})
	if filter.Name != "" {
		filters["name"] = filter.Name
	}
	if filter.Type != "" {
		filters["type"] = filter.Type
	}
	if filter.Status != "" {
		filters["status"] = filter.Status
	}
	if filter.Category != "" {
		filters["category"] = filter.Category
	}

	return s.templateRepo.List(ctx, offset, filter.Size, filters)
}

// RenderTemplate 渲染模板
func (s *TemplateService) RenderTemplate(ctx context.Context, templateID uint, variables map[string]interface{}) (*template.RenderResult, error) {
	// 获取模板
	tmpl, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// 渲染模板
	result, err := s.engine.RenderTemplate(tmpl, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}

	return result, nil
}

// PreviewTemplate 预览模板
func (s *TemplateService) PreviewTemplate(ctx context.Context, req *PreviewRequest) (*template.PreviewResult, error) {
	// 验证模板语法
	if err := s.engine.ValidateTemplate(req.Subject, false); err != nil {
		return nil, fmt.Errorf("invalid subject template: %w", err)
	}
	if err := s.engine.ValidateTemplate(req.Content, req.IsHTML); err != nil {
		return nil, fmt.Errorf("invalid content template: %w", err)
	}

	// 预览模板
	result, err := s.engine.PreviewTemplate(req.Subject, req.Content, req.Variables, req.IsHTML)
	if err != nil {
		return nil, fmt.Errorf("failed to preview template: %w", err)
	}

	return result, nil
}

// ActivateTemplate 激活模板
func (s *TemplateService) ActivateTemplate(ctx context.Context, templateID uint) error {
	tmpl, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	tmpl.Status = model.TemplateStatusActive
	if err := s.templateRepo.Update(ctx, tmpl); err != nil {
		return fmt.Errorf("failed to activate template: %w", err)
	}

	logger.Info("Activated template: %s (ID: %d)", tmpl.Name, tmpl.ID)
	return nil
}

// DeactivateTemplate 停用模板
func (s *TemplateService) DeactivateTemplate(ctx context.Context, templateID uint) error {
	tmpl, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	tmpl.Status = model.TemplateStatusDraft
	if err := s.templateRepo.Update(ctx, tmpl); err != nil {
		return fmt.Errorf("failed to deactivate template: %w", err)
	}

	logger.Info("Deactivated template: %s (ID: %d)", tmpl.Name, tmpl.ID)
	return nil
}

// CloneTemplate 克隆模板
func (s *TemplateService) CloneTemplate(ctx context.Context, templateID uint, newName string) (*model.Template, error) {
	// 获取原模板
	original, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get original template: %w", err)
	}

	// 创建克隆模板
	clone := &model.Template{
		Name:      newName,
		Type:      original.Type,
		Subject:   original.Subject,
		Content:   original.Content,
		Variables: original.Variables,
		Settings:  original.Settings,
		Version:   1,
		Status:    model.TemplateStatusDraft,
	}

	if err := s.CreateTemplate(ctx, clone); err != nil {
		return nil, fmt.Errorf("failed to create cloned template: %w", err)
	}

	logger.Info("Cloned template %s to %s", original.Name, newName)
	return clone, nil
}

// GetTemplateStats 获取模板统计信息
func (s *TemplateService) GetTemplateStats(ctx context.Context) (*TemplateStats, error) {
	// 简化实现，返回基本统计
	stats := &TemplateStats{
		TotalTemplates:  0,
		ActiveTemplates: 0,
		DraftTemplates:  0,
		EmailTemplates:  0,
		SMSTemplates:    0,
		PushTemplates:   0,
	}

	// 这里可以添加实际的统计查询
	return stats, nil
}

// validateTemplate 验证模板
func (s *TemplateService) validateTemplate(tmpl *model.Template) error {
	if tmpl.Name == "" {
		return fmt.Errorf("template name is required")
	}

	if tmpl.Content == "" {
		return fmt.Errorf("template content is required")
	}

	if tmpl.Type == "" {
		return fmt.Errorf("template type is required")
	}

	// 验证模板类型
	validTypes := []model.ChannelType{
		model.ChannelTypeEmail,
		model.ChannelTypeSMS,
		model.ChannelTypePush,
		model.ChannelTypeWebhook,
	}

	isValidType := false
	for _, validType := range validTypes {
		if tmpl.Type == validType {
			isValidType = true
			break
		}
	}

	if !isValidType {
		return fmt.Errorf("invalid template type: %s", tmpl.Type)
	}

	return nil
}

// isHTMLTemplate 判断是否为HTML模板
func (s *TemplateService) isHTMLTemplate(tmpl *model.Template) bool {
	if tmpl.Type == model.ChannelTypeEmail {
		settings := tmpl.GetSettings()
		if contentType, ok := settings["content_type"].(string); ok {
			return contentType == "html"
		}
	}
	return false
}

// extractTemplateVariables 提取模板变量
func (s *TemplateService) extractTemplateVariables(tmpl *model.Template) (map[string]interface{}, error) {
	variables := make(map[string]interface{})

	// 从主题中提取变量
	subjectVars, err := s.engine.ExtractVariables(tmpl.Subject)
	if err != nil {
		return nil, fmt.Errorf("failed to extract subject variables: %w", err)
	}

	// 从内容中提取变量
	contentVars, err := s.engine.ExtractVariables(tmpl.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to extract content variables: %w", err)
	}

	// 合并变量
	allVars := append(subjectVars, contentVars...)
	for _, varName := range allVars {
		if _, exists := variables[varName]; !exists {
			variables[varName] = ""
		}
	}

	return variables, nil
}

// TemplateFilter 模板过滤条件
type TemplateFilter struct {
	Name     string                 `json:"name"`
	Type     model.ChannelType      `json:"type"`
	Status   model.TemplateStatus   `json:"status"`
	Category model.TemplateCategory `json:"category"`
	Page     int                    `json:"page"`
	Size     int                    `json:"size"`
}

// PreviewRequest 预览请求
type PreviewRequest struct {
	Subject   string                 `json:"subject"`
	Content   string                 `json:"content"`
	Variables map[string]interface{} `json:"variables"`
	IsHTML    bool                   `json:"is_html"`
}

// TemplateStats 模板统计信息
type TemplateStats struct {
	TotalTemplates   int64 `json:"total_templates"`
	ActiveTemplates  int64 `json:"active_templates"`
	DraftTemplates   int64 `json:"draft_templates"`
	EmailTemplates   int64 `json:"email_templates"`
	SMSTemplates     int64 `json:"sms_templates"`
	PushTemplates    int64 `json:"push_templates"`
	WebhookTemplates int64 `json:"webhook_templates"`
}
