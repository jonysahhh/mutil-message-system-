package handler

import (
	"net/http"
	"strconv"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// ConfigHandler 配置处理器
type ConfigHandler struct {
	configService *service.ConfigService
}

// NewConfigHandler 创建配置处理器
func NewConfigHandler(configService *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{
		configService: configService,
	}
}

// CreateConfig 创建配置
func (h *ConfigHandler) CreateConfig(c *gin.Context) {
	var req CreateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	config := &model.SystemConfig{
		Key:         req.Key,
		Value:       req.Value,
		Type:        model.ConfigType(req.Type),
		Category:    req.Category,
		Description: req.Description,
		IsPublic:    req.IsPublic,
	}

	if err := h.configService.CreateConfig(c.Request.Context(), config); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to create config: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(config))
}

// GetConfig 获取配置
func (h *ConfigHandler) GetConfig(c *gin.Context) {
	key := c.Param("key")

	config, err := h.configService.GetConfig(key)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Config not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(config))
}

// UpdateConfig 更新配置
func (h *ConfigHandler) UpdateConfig(c *gin.Context) {
	key := c.Param("key")

	var req UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 设置配置值
	if err := h.configService.SetConfig(key, req.Value, req.Description); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update config: "+err.Error()))
		return
	}

	// 获取更新后的配置
	config, err := h.configService.GetConfig(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get updated config: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(config))
}

// DeleteConfig 删除配置
func (h *ConfigHandler) DeleteConfig(c *gin.Context) {
	key := c.Param("key")

	if err := h.configService.DeleteConfig(key); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to delete config: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Config deleted successfully"}))
}

// GetConfigs 获取配置列表
func (h *ConfigHandler) GetConfigs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	filter := &service.ConfigFilter{
		Category: c.Query("category"),
		Type:     c.Query("type"),
		Key:      c.Query("key"),
		Page:     page,
		Size:     size,
	}

	configs, total, err := h.configService.GetConfigList(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get configs: "+err.Error()))
		return
	}

	response := gin.H{
		"list":  configs,
		"total": total,
		"page":  page,
		"size":  size,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// GetConfigsByCategory 根据分类获取配置
func (h *ConfigHandler) GetConfigsByCategory(c *gin.Context) {
	category := c.Param("category")

	configs, err := h.configService.GetConfigsByCategory(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get configs: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(configs))
}

// GetPublicConfigs 获取公开配置
func (h *ConfigHandler) GetPublicConfigs(c *gin.Context) {
	// 暂时返回所有配置
	configs, err := h.configService.GetAllConfigs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get public configs: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(configs))
}

// BatchUpdateConfigs 批量更新配置
func (h *ConfigHandler) BatchUpdateConfigs(c *gin.Context) {
	var req BatchUpdateConfigsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 逐个更新配置
	for _, item := range req.Configs {
		if err := h.configService.SetConfig(item.Key, item.Value, item.Description); err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update config "+item.Key+": "+err.Error()))
			return
		}
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Configs updated successfully"}))
}

// ResetConfig 重置配置为默认值
func (h *ConfigHandler) ResetConfig(c *gin.Context) {
	key := c.Param("key")

	// 暂时删除配置作为重置
	if err := h.configService.DeleteConfig(key); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to reset config: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Config reset successfully"}))
}

// ValidateConfig 验证配置值
func (h *ConfigHandler) ValidateConfig(c *gin.Context) {
	var req ValidateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 简单验证
	isValid := req.Value != ""
	message := "Valid"
	if !isValid {
		message = "Value cannot be empty"
	}

	response := &ConfigValidationResponse{
		Valid:   isValid,
		Message: message,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// ExportConfigs 导出配置
func (h *ConfigHandler) ExportConfigs(c *gin.Context) {
	category := c.Query("category")

	var configs interface{}
	var err error

	if category != "" {
		configs, err = h.configService.GetConfigsByCategory(category)
	} else {
		configs, err = h.configService.GetAllConfigs()
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to export configs: "+err.Error()))
		return
	}

	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", "attachment; filename=configs.json")
	c.JSON(http.StatusOK, configs)
}

// ImportConfigs 导入配置
func (h *ConfigHandler) ImportConfigs(c *gin.Context) {
	var req ImportConfigsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 简单的导入逻辑
	imported := 0
	for _, config := range req.Configs {
		if err := h.configService.SetConfig(config.Key, config.Value, config.Description); err == nil {
			imported++
		}
	}

	result := gin.H{
		"total_configs":    len(req.Configs),
		"imported_configs": imported,
		"skipped_configs":  len(req.Configs) - imported,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// 请求结构体
type CreateConfigRequest struct {
	Key         string `json:"key" binding:"required"`
	Value       string `json:"value" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	IsPublic    bool   `json:"is_public"`
}

type UpdateConfigRequest struct {
	Value       string `json:"value" binding:"required"`
	Description string `json:"description"`
	IsPublic    *bool  `json:"is_public"`
}

type BatchUpdateConfigsRequest struct {
	Configs []ConfigItem `json:"configs" binding:"required"`
}

type ConfigItem struct {
	Key         string `json:"key" binding:"required"`
	Value       string `json:"value" binding:"required"`
	Description string `json:"description"`
}

type ValidateConfigRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
	Type  string `json:"type" binding:"required"`
}

type ImportConfigsRequest struct {
	Configs           []model.SystemConfig `json:"configs" binding:"required"`
	OverwriteExisting bool                 `json:"overwrite_existing"`
}

// 响应结构体
type ConfigValidationResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
}
