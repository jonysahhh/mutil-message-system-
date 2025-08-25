package handler

import (
	"net/http"
	"strconv"
	"strings"

	"multi-message-system/internal/middleware"
	"multi-message-system/internal/model"
	"multi-message-system/internal/service"
	"multi-message-system/pkg/snowflake"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
	authService *service.AuthService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *service.UserService, authService *service.AuthService) *UserHandler {
	return &UserHandler{
		userService: userService,
		authService: authService,
	}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取JWT令牌
// @Tags 用户认证
// @Accept json
// @Produce json
// @Param login body model.LoginRequest true "登录信息"
// @Success 200 {object} model.Response{data=service.LoginResult}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	result, err := h.authService.Login(c, req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出，令牌失效
// @Tags 用户认证
// @Security BearerAuth
// @Produce json
// @Success 200 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {

	if err := h.authService.Logout(c); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Logged out successfully"}))
}

// RefreshToken 刷新令牌
// @Summary 刷新JWT令牌
// @Description 刷新即将过期的JWT令牌
// @Tags 用户认证
// @Security BearerAuth
// @Produce json
// @Success 200 {object} model.Response{data=service.RefreshResult}
// @Failure 401 {object} model.Response
// @Router /api/v1/auth/refresh [post]
func (h *UserHandler) RefreshToken(c *gin.Context) {
	token := c.GetHeader("Authorization")
	realToken := strings.TrimPrefix(token, "Bearer ")

	result, err := h.authService.RefreshToken(c, realToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// GetProfile 获取用户资料
// @Summary 获取当前用户资料
// @Description 获取当前登录用户的详细资料
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Success 200 {object} model.Response{data=model.User}
// @Failure 401 {object} model.Response
// @Router /api/v1/users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// UpdateProfile 更新用户资料
// @Summary 更新当前用户资料
// @Description 更新当前登录用户的资料信息
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param profile body UpdateProfileRequest true "用户资料"
// @Success 200 {object} model.Response{data=model.User}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	// 更新用户信息
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update profile"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// ChangePassword 修改密码
// @Summary 修改用户密码
// @Description 修改当前登录用户的密码
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param password body ChangePasswordRequest true "密码信息"
// @Success 200 {object} model.Response
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/users/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "User not authenticated"))
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Password changed successfully"}))
}

// GetUsers 获取用户列表
// @Summary 获取用户列表
// @Description 获取系统用户列表（需要管理员权限）
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param username query string false "用户名过滤"
// @Param status query string false "状态过滤"
// @Success 200 {object} model.Response{data=model.PageResponse}
// @Failure 401 {object} model.Response
// @Failure 403 {object} model.Response
// @Router /api/v1/users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	username := c.Query("username")
	status := c.Query("status")

	filter := &service.UserFilter{
		Username: username,
		Page:     page,
		Size:     size,
	}

	if status != "" {
		filter.Status = status
	}

	users, total, err := h.userService.GetUsers(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get users"))
		return
	}

	c.JSON(http.StatusOK, model.PagedResponse(users, total, page, size))
}

// CreateUser 创建用户
// @Summary 创建新用户
// @Description 创建新的系统用户（需要管理员权限）
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "用户信息"
// @Success 201 {object} model.Response{data=model.User}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 403 {object} model.Response
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	user := &model.User{
		ID:       snowflake.GenerateIDString(),
		Username: req.Username,
		Email:    req.Email,
		FullName: req.FullName,
		Status:   model.StatusActive,
	}

	if err := user.SetPassword(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid password"))
		return
	}

	if err := h.userService.CreateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(user))
}

// GetUser 获取用户详情
// @Summary 获取用户详情
// @Description 根据用户ID获取用户详细信息（需要管理员权限）
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} model.Response{data=model.User}
// @Failure 401 {object} model.Response
// @Failure 403 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userService.GetUser(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// UpdateUser 更新用户
// @Summary 更新用户信息
// @Description 更新指定用户的信息（需要管理员权限）
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body UpdateUserRequest true "用户信息"
// @Success 200 {object} model.Response{data=model.User}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 403 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "User not found"))
		return
	}

	// 更新用户信息
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Status != "" {
		user.Status = model.Status(req.Status)
	}

	if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除指定用户（需要管理员权限）
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 403 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if err := h.userService.DeleteUser(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "User deleted successfully"}))
}

// 请求结构体定义

// UserUpdateProfileRequest 更新资料请求
type UserUpdateProfileRequest struct {
	FullName string `json:"full_name"`
	Avatar   string `json:"avatar"`
}

// UserChangePasswordRequest 修改密码请求
type UserChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Status   string `json:"status"`
}
