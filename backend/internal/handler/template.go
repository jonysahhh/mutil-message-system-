package handler

import (
	"net/http"
	"strconv"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// TemplateHandler 模板处理器
type TemplateHandler struct {
	templateService *service.TemplateService
}

// NewTemplateHandler 创建模板处理器
func NewTemplateHandler(templateService *service.TemplateService) *TemplateHandler {
	return &TemplateHandler{
		templateService: templateService,
	}
}

// CreateTemplate 创建模板
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 验证变量格式
	if req.Variables != nil && len(req.Variables) > 0 {
		if err := req.Variables.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid variables: "+err.Error()))
			return
		}
	}

	template := &model.Template{
		Name:        req.Name,
		Type:        req.Type,
		Subject:     req.Subject,
		Content:     req.Content,
		Variables:   req.Variables,
		Settings:    req.Settings,
		Description: req.Description,
		Category:    req.Category,
		Status:      model.TemplateStatusDraft,
	}

	if err := h.templateService.CreateTemplate(c.Request.Context(), template); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to create template: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(template))
}

// GetTemplate 获取模板详情
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	template, err := h.templateService.GetTemplate(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Template not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(template))
}

// UpdateTemplate 更新模板
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	var req UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 获取现有模板
	template, err := h.templateService.GetTemplate(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Template not found"))
		return
	}

	// 更新字段
	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Type != "" {
		template.Type = req.Type
	}
	if req.Subject != "" {
		template.Subject = req.Subject
	}
	if req.Category != "" {
		template.Category = req.Category
	}
	if req.Content != "" {
		template.Content = req.Content
	}
	if req.Variables != nil && len(req.Variables) > 0 {
		// 验证变量格式
		if err := req.Variables.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid variables: "+err.Error()))
			return
		}
		template.Variables = req.Variables
	}
	if req.Settings != nil {
		template.Settings = req.Settings
	}
	if req.Description != "" {
		template.Description = req.Description
	}

	if err := h.templateService.UpdateTemplate(c, template); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update template: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(template))
}

// DeleteTemplate 删除模板
func (h *TemplateHandler) DeleteTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	if err := h.templateService.DeleteTemplate(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to delete template: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Template deleted successfully"}))
}

// GetTemplates 获取模板列表
func (h *TemplateHandler) GetTemplates(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	filter := &service.TemplateFilter{
		Name:     c.Query("name"),
		Type:     model.ChannelType(c.Query("type")),
		Status:   model.TemplateStatus(c.Query("status")),
		Category: model.TemplateCategory(c.Query("category")),
		Page:     page,
		Size:     size,
	}

	templates, total, err := h.templateService.GetTemplates(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get templates: "+err.Error()))
		return
	}

	response := gin.H{
		"list":  templates,
		"total": total,
		"page":  page,
		"size":  size,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// PreviewTemplate 预览模板
func (h *TemplateHandler) PreviewTemplate(c *gin.Context) {
	var req PreviewTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 将新格式的变量转换为预览所需的格式
	variablesMap := make(map[string]interface{})
	if req.Variables != nil {
		variablesMap = req.Variables.ToMap()
	}

	result, err := h.templateService.PreviewTemplate(c.Request.Context(), &service.PreviewRequest{
		Subject:   req.Subject,
		Content:   req.Content,
		Variables: variablesMap,
		IsHTML:    req.IsHTML,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Failed to preview template: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// CloneTemplate 克隆模板
func (h *TemplateHandler) CloneTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	var req CloneTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	newTemplate, err := h.templateService.CloneTemplate(c.Request.Context(), uint(id), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to clone template: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(newTemplate))
}

// ActivateTemplate 激活模板
func (h *TemplateHandler) ActivateTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	if err := h.templateService.ActivateTemplate(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to activate template: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Template activated successfully"}))
}

// DeactivateTemplate 停用模板
func (h *TemplateHandler) DeactivateTemplate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid template ID"))
		return
	}

	if err := h.templateService.DeactivateTemplate(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to deactivate template: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Template deactivated successfully"}))
}

// GetTemplateStats 获取模板统计
func (h *TemplateHandler) GetTemplateStats(c *gin.Context) {
	stats, err := h.templateService.GetTemplateStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get template stats: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// CreateTemplateRequest 创建模板请求
type CreateTemplateRequest struct {
	Name        string                  `json:"name" binding:"required"`
	Type        model.ChannelType       `json:"type" binding:"required"`
	Subject     string                  `json:"subject"`
	Content     string                  `json:"content" binding:"required"`
	Variables   model.TemplateVariables `json:"variables"`
	Settings    model.JSON              `json:"settings"`
	Description string                  `json:"description"`
	Category    string                  `json:"category"`
}

// UpdateTemplateRequest 更新模板请求
type UpdateTemplateRequest struct {
	Name        string                  `json:"name"`
	Type        model.ChannelType       `json:"type"`
	Subject     string                  `json:"subject"`
	Content     string                  `json:"content"`
	Variables   model.TemplateVariables `json:"variables"`
	Settings    model.JSON              `json:"settings"`
	Description string                  `json:"description"`
	Category    string                  `json:"category"`
}

// PreviewTemplateRequest 预览模板请求
type PreviewTemplateRequest struct {
	Subject   string                  `json:"subject"`
	Content   string                  `json:"content" binding:"required"`
	Variables model.TemplateVariables `json:"variables"`
	IsHTML    bool                    `json:"is_html"`
}

// CloneTemplateRequest 克隆模板请求
type CloneTemplateRequest struct {
	Name string `json:"name" binding:"required"`
}
