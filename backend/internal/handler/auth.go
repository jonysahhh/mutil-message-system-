package handler

import (
	"net/http"
	"strings"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *service.AuthService
	userService *service.UserService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *service.AuthService, userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	result, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// RefreshToken 刷新令牌
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Authorization header required"))
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Invalid authorization header format"))
		return
	}

	result, err := h.authService.RefreshToken(c.Request.Context(), tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Failed to refresh token: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// GetProfile 获取用户资料
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	// 不返回敏感信息
	profile := &UserProfile{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		FullName: user.FullName,
		Avatar:   user.Avatar,
		Status:   user.Status,
		Roles:    getUserRoles(user),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(profile))
}

// UpdateProfile 更新用户资料
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 获取当前用户
	user, err := h.userService.GetUser(c.Request.Context(), userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	// 更新字段
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update profile: "+err.Error()))
		return
	}

	// 返回更新后的资料
	profile := &UserProfile{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		FullName: user.FullName,
		Avatar:   user.Avatar,
		Status:   user.Status,
		Roles:    getUserRoles(user),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(profile))
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	if err := h.userService.ChangePassword(c.Request.Context(), userID.(string), req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Failed to change password: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Password changed successfully"}))
}

// ValidateToken 验证令牌
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Authorization header required"))
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Invalid authorization header format"))
		return
	}

	claims, err := h.authService.ValidateToken(c.Request.Context(), tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Invalid token: "+err.Error()))
		return
	}

	response := &TokenValidationResponse{
		Valid:     claims.Valid,
		UserID:    claims.User.ID,
		Username:  claims.User.Username,
		Roles:     []string{}, // 这里需要从User中获取角色
		IssuedAt:  0,          // 这里需要从JWT claims中获取
		ExpiresAt: claims.ExpiresAt.Unix(),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// CheckPermission 检查权限
func (h *AuthHandler) CheckPermission(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	var req CheckPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	// 简化的权限检查 - 暂时总是返回true
	_ = userID // 避免未使用变量警告
	hasPermission := true

	response := &PermissionCheckResponse{
		HasPermission: hasPermission,
		Resource:      req.Resource,
		Action:        req.Action,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// getUserRoles 获取用户角色列表
func getUserRoles(user *model.User) []string {
	roles := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = role.Name
	}
	return roles
}

// 请求和响应结构体
type UpdateProfileRequest struct {
	FullName string `json:"full_name"`
	Avatar   string `json:"avatar"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type CheckPermissionRequest struct {
	Resource string `json:"resource" binding:"required"`
	Action   string `json:"action" binding:"required"`
}

type UserProfile struct {
	ID       string       `json:"id"`
	Username string       `json:"username"`
	Email    string       `json:"email"`
	FullName string       `json:"full_name"`
	Avatar   string       `json:"avatar"`
	Status   model.Status `json:"status"`
	Roles    []string     `json:"roles"`
}

type TokenValidationResponse struct {
	Valid     bool     `json:"valid"`
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	IssuedAt  int64    `json:"issued_at"`
	ExpiresAt int64    `json:"expires_at"`
}

type PermissionCheckResponse struct {
	HasPermission bool   `json:"has_permission"`
	Resource      string `json:"resource"`
	Action        string `json:"action"`
}
