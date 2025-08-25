package handler

import (
	"net/http"
	"strconv"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// RoutingHandler 路由处理器
type RoutingHandler struct {
	routingService *service.RoutingService
}

// NewRoutingHandler 创建路由处理器
func NewRoutingHandler(routingService *service.RoutingService) *RoutingHandler {
	return &RoutingHandler{
		routingService: routingService,
	}
}

// CreateRule 创建路由规则
func (h *RoutingHandler) CreateRule(c *gin.Context) {
	var req CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	rule := &model.RoutingRule{
		Name:        req.Name,
		Description: req.Description,
		Priority:    req.Priority,
		Conditions:  req.Conditions,
		Actions:     req.Actions,
		Enabled:     req.Enabled,
	}

	if err := h.routingService.CreateRule(c, rule); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to create routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(rule))
}

// GetRule 获取路由规则详情
func (h *RoutingHandler) GetRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid rule ID"))
		return
	}

	rule, err := h.routingService.GetRule(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Routing rule not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(rule))
}

// UpdateRule 更新路由规则
func (h *RoutingHandler) UpdateRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid rule ID"))
		return
	}

	var req UpdateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 获取现有规则
	rule, err := h.routingService.GetRule(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Routing rule not found"))
		return
	}

	// 更新字段
	if req.Name != "" {
		rule.Name = req.Name
	}
	if req.Description != "" {
		rule.Description = req.Description
	}
	if req.Priority != nil {
		rule.Priority = *req.Priority
	}
	if req.Conditions != nil {
		rule.Conditions = req.Conditions
	}
	if req.Actions != nil {
		rule.Actions = req.Actions
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}

	if err := h.routingService.UpdateRule(c, rule); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(rule))
}

// DeleteRule 删除路由规则
func (h *RoutingHandler) DeleteRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid rule ID"))
		return
	}

	if err := h.routingService.DeleteRule(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to delete routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Routing rule deleted successfully"}))
}

// GetRules 获取路由规则列表
func (h *RoutingHandler) GetRules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	var enabled *bool
	if enabledStr := c.Query("enabled"); enabledStr != "" {
		if enabledVal, err := strconv.ParseBool(enabledStr); err == nil {
			enabled = &enabledVal
		}
	}

	var priority *int
	if priorityStr := c.Query("priority"); priorityStr != "" {
		if priorityVal, err := strconv.Atoi(priorityStr); err == nil {
			priority = &priorityVal
		}
	}

	filter := &service.RuleFilter{
		Name:     c.Query("name"),
		Enabled:  enabled,
		Priority: priority,
		Page:     page,
		Size:     size,
	}

	rules, total, err := h.routingService.GetRules(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get routing rules: "+err.Error()))
		return
	}

	response := gin.H{
		"list":  rules,
		"total": total,
		"page":  page,
		"size":  size,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// EnableRule 启用路由规则
func (h *RoutingHandler) EnableRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid rule ID"))
		return
	}

	if err := h.routingService.EnableRule(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to enable routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Routing rule enabled successfully"}))
}

// DisableRule 禁用路由规则
func (h *RoutingHandler) DisableRule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid rule ID"))
		return
	}

	if err := h.routingService.DisableRule(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to disable routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Routing rule disabled successfully"}))
}

// TestRule 测试路由规则
func (h *RoutingHandler) TestRule(c *gin.Context) {
	var req TestRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 创建测试规则
	rule := &model.RoutingRule{
		Name:       "Test Rule",
		Priority:   req.Priority,
		Conditions: req.Conditions,
		Actions:    req.Actions,
	}

	// 创建测试消息
	testMessage := &model.Message{
		Source:      req.TestMessage.Source,
		Priority:    req.TestMessage.Priority,
		ChannelType: req.TestMessage.ChannelType,
		Content:     req.TestMessage.Content,
		Recipient:   req.TestMessage.Recipient,
	}

	result, err := h.routingService.TestRule(c.Request.Context(), rule, testMessage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to test routing rule: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// CreateRuleRequest 创建路由规则请求
type CreateRuleRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Priority    string                 `json:"priority"`
	Conditions  map[string]interface{} `json:"conditions" binding:"required"`
	Actions     map[string]interface{} `json:"actions" binding:"required"`
	Enabled     bool                   `json:"enabled"`
}

// UpdateRuleRequest 更新路由规则请求
type UpdateRuleRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Priority    *string                `json:"priority"`
	Conditions  map[string]interface{} `json:"conditions"`
	Actions     map[string]interface{} `json:"actions"`
	Enabled     *bool                  `json:"enabled"`
}

// TestRuleRequest 测试路由规则请求
type TestRuleRequest struct {
	Priority    string                 `json:"priority"`
	Conditions  map[string]interface{} `json:"conditions" binding:"required"`
	Actions     map[string]interface{} `json:"actions" binding:"required"`
	TestMessage TestMessage            `json:"test_message" binding:"required"`
}

// TestMessage 测试消息
type TestMessage struct {
	Source      string            `json:"source"`
	Priority    model.Priority    `json:"priority"`
	ChannelType model.ChannelType `json:"channel_type"`
	Content     string            `json:"content"`
	Recipient   string            `json:"recipient"`
}
