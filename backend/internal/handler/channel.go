package handler

import (
	"net/http"
	"strconv"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// ChannelHandler 渠道处理器
type ChannelHandler struct {
	channelService *service.ChannelService
}

// NewChannelHandler 创建渠道处理器
func NewChannelHandler(channelService *service.ChannelService) *ChannelHandler {
	return &ChannelHandler{
		channelService: channelService,
	}
}

// CreateChannel 创建渠道
func (h *ChannelHandler) CreateChannel(c *gin.Context) {
	var req CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	channel := &model.Channel{
		Name:           req.Name,
		Type:           req.Type,
		Description:    req.Description,
		AuthConfig:     req.AuthConfig,
		Settings:       req.Settings,
		Enabled:        *req.Enabled,
		Status:         model.ChannelStatusUnknown,
		Endpoint:       req.Endpoint,
		MaxConcurrency: req.MaxConcurrency,
		Timeout:        req.Timeout,
		MaxRetries:     req.MaxRetries,
	}

	if err := h.channelService.CreateChannel(c.Request.Context(), channel); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to create channel: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(channel))
}

// GetChannel 获取渠道详情
func (h *ChannelHandler) GetChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel ID"))
		return
	}

	channel, err := h.channelService.GetChannel(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Channel not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(channel))
}

// UpdateChannel 更新渠道
func (h *ChannelHandler) UpdateChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel ID"))
		return
	}

	var req UpdateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 获取现有渠道
	channel, err := h.channelService.GetChannel(c, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Channel not found"))
		return
	}

	// 更新字段
	if req.Name != "" {
		channel.Name = req.Name
	}
	if req.Type != "" {
		channel.Type = req.Type
	}
	if req.Description != "" {
		channel.Description = req.Description
	}
	if req.AuthConfig != nil {
		channel.AuthConfig = req.AuthConfig
	}
	if req.Settings != nil {
		channel.Settings = req.Settings
	}
	if req.Enabled != nil {
		channel.Enabled = *req.Enabled
	}
	if req.Endpoint != "" {
		channel.Endpoint = req.Endpoint
	}
	if req.MaxConcurrency != 0 {
		channel.MaxConcurrency = req.MaxConcurrency
	}

	if req.Timeout != 0 {
		channel.Timeout = req.Timeout
	}
	if req.MaxRetries != 0 {
		channel.MaxRetries = req.MaxRetries
	}
	if req.Status != "" {
		channel.Status = req.Status
	}

	if err := h.channelService.UpdateChannel(c.Request.Context(), channel); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update channel: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(channel))
}

// DeleteChannel 删除渠道
func (h *ChannelHandler) DeleteChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel ID"))
		return
	}

	if err := h.channelService.DeleteChannel(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to delete channel: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Channel deleted successfully"}))
}

// GetChannels 获取渠道列表
func (h *ChannelHandler) GetChannels(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	filter := &service.ChannelFilter{
		Type:   c.Query("type"),
		Status: c.Query("status"),
		Name:   c.Query("name"),
		Page:   page,
		Size:   size,
	}

	channels, total, err := h.channelService.GetChannels(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get channels: "+err.Error()))
		return
	}

	response := gin.H{
		"list":  channels,
		"total": total,
		"page":  page,
		"size":  size,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// TestChannel 测试渠道连接
func (h *ChannelHandler) TestChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel ID"))
		return
	}

	if err := h.channelService.TestChannel(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Channel test failed: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Channel test successful"}))
}

// GetChannelsByType 根据类型获取渠道
func (h *ChannelHandler) GetChannelsByType(c *gin.Context) {
	channelType := model.ChannelType(c.Query("type"))
	if channelType == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel type"))
		return
	}

	channels, err := h.channelService.GetChannelsByType(c, channelType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get channels: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(channels))
}

// CreateChannelRequest 创建渠道请求
type CreateChannelRequest struct {
	Name           string                 `json:"name" binding:"required"`
	Type           model.ChannelType      `json:"type" binding:"required"`
	Description    string                 `json:"description"`
	AuthConfig     map[string]interface{} `json:"auth_config" binding:"required"`
	Settings       map[string]interface{} `json:"settings"`
	Enabled        *bool                  `json:"enabled"`
	Endpoint       string                 `json:"endpoint" binding:"required"`
	MaxConcurrency int                    `json:"max_concurrency"`
	Timeout        int                    `json:"timeout"`
	MaxRetries     int                    `json:"max_retries"`
	Status         model.ChannelStatus    `json:"status"`
}

// UpdateChannelRequest 更新渠道请求
type UpdateChannelRequest struct {
	Name           string                 `json:"name" binding:"required"`
	Type           model.ChannelType      `json:"type" binding:"required"`
	Description    string                 `json:"description"`
	AuthConfig     map[string]interface{} `json:"auth_config" binding:"required"`
	Settings       map[string]interface{} `json:"settings"`
	Enabled        *bool                  `json:"enabled"`
	Endpoint       string                 `json:"endpoint" binding:"required"`
	MaxConcurrency int                    `json:"max_concurrency"`
	Timeout        int                    `json:"timeout"`
	MaxRetries     int                    `json:"max_retries"`
	Status         model.ChannelStatus    `json:"status"`
}
