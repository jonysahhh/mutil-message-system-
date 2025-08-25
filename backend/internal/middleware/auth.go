package middleware

import (
	"net/http"
	"strings"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/auth"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
type AuthMiddleware struct {
	jwtManager        *auth.JWTManager
	permissionChecker auth.PermissionChecker
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(jwtManager *auth.JWTManager, permissionChecker auth.PermissionChecker) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager:        jwtManager,
		permissionChecker: permissionChecker,
	}
}

// RequireAuth 要求认证
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := m.extractToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Missing authorization token"))
			c.Abort()
			return
		}

		// 验证令牌
		claims, err := m.jwtManager.ValidateToken(token)
		if err != nil {
			logger.Warn("Invalid token from %s: %v", c.ClientIP(), err)
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Invalid authorization token"))
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)
		c.Set("token_claims", claims)

		logger.Debug("User %s (%d) authenticated", claims.Username, claims.UserID)
		c.Next()
	}
}

// RequirePermission 要求权限
func (m *AuthMiddleware) RequirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先检查是否已认证
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Authentication required"))
			c.Abort()
			return
		}
		uid, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Invalid user ID"))
			c.Abort()
			return
		}

		// 检查权限
		if !m.permissionChecker.HasPermission(c, uid, resource, action) {
			username, _ := c.Get("username")
			logger.Warn("User %s (%d) denied access to %s.%s", username, uid, resource, action)
			c.JSON(http.StatusForbidden, model.ErrorResponseWithCode(403, "Insufficient permissions"))
			c.Abort()
			return
		}

		logger.Debug("User %d granted access to %s.%s", uid, resource, action)
		c.Next()
	}
}

// RequireRole 要求角色
func (m *AuthMiddleware) RequireRole(roleId uint) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先检查是否已认证
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Authentication required"))
			c.Abort()
			return
		}

		uid, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Invalid user ID"))
			c.Abort()
			return
		}

		// 检查角色
		if !m.permissionChecker.HasRole(c, uid, roleId) {
			username, _ := c.Get("username")
			logger.Warn("User %s (%d) denied access, required role: %d", username, uid, roleId)
			c.JSON(http.StatusForbidden, model.ErrorResponseWithCode(403, "Insufficient role"))
			c.Abort()
			return
		}

		logger.Debug("User %d has required role: %d", uid, roleId)
		c.Next()
	}
}

// RequireAnyRole 要求任意角色
func (m *AuthMiddleware) RequireAnyRole(roleIds ...uint) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先检查是否已认证
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Authentication required"))
			c.Abort()
			return
		}

		uid, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Invalid user ID"))
			c.Abort()
			return
		}

		// 检查是否有任意角色
		hasRole := false
		for _, roleId := range roleIds {
			if m.permissionChecker.HasRole(c.Request.Context(), uid, roleId) {
				hasRole = true
				break
			}
		}

		if !hasRole {
			username, _ := c.Get("username")
			logger.Warn("User %s (%d) denied access, required any role: %v", username, uid, roleIds)
			c.JSON(http.StatusForbidden, model.ErrorResponseWithCode(403, "Insufficient role"))
			c.Abort()
			return
		}

		logger.Debug("User %d has one of required roles: %v", uid, roleIds)
		c.Next()
	}
}

// OptionalAuth 可选认证
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := m.extractToken(c)
		if token == "" {
			c.Next()
			return
		}

		// 验证令牌
		claims, err := m.jwtManager.ValidateToken(token)
		if err != nil {
			logger.Debug("Invalid optional token from %s: %v", c.ClientIP(), err)
			c.Next()
			return
		}

		// 将用户信息存储到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)
		c.Set("token_claims", claims)

		logger.Debug("Optional auth: User %s (%d) authenticated", claims.Username, claims.UserID)
		c.Next()
	}
}

// RequireAdmin 要求管理员权限
func (m *AuthMiddleware) RequireAdmin() gin.HandlerFunc {
	return m.RequireRole(1)
}

// RequireOperator 要求操作员权限
func (m *AuthMiddleware) RequireOperator() gin.HandlerFunc {
	return m.RequireAnyRole(1, 2)
}

// extractToken 从请求中提取令牌
func (m *AuthMiddleware) extractToken(c *gin.Context) string {
	// 从Authorization头获取
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		// Bearer token格式
		if strings.HasPrefix(authHeader, "Bearer ") {
			return strings.TrimPrefix(authHeader, "Bearer ")
		}
		// 直接token格式
		return authHeader
	}

	// 从查询参数获取
	token := c.Query("token")
	if token != "" {
		return token
	}

	// 从Cookie获取
	cookie, err := c.Cookie("auth_token")
	if err == nil && cookie != "" {
		return cookie
	}

	return ""
}

// GetCurrentUser 获取当前用户信息
func GetCurrentUser(c *gin.Context) *CurrentUser {
	userID, exists := c.Get("user_id")
	if !exists {
		return nil
	}

	uid, ok := userID.(string)
	if !ok {
		return nil
	}

	username, _ := c.Get("username")
	email, _ := c.Get("email")
	roles, _ := c.Get("roles")

	user := &CurrentUser{
		ID:       uid,
		Username: username.(string),
		Email:    email.(string),
	}

	if roleList, ok := roles.([]uint); ok {
		user.Roles = roleList
	}

	return user
}

// GetCurrentUserID 获取当前用户ID
func GetCurrentUserID(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}

	uid, ok := userID.(string)
	if !ok {
		return ""
	}

	return uid
}

// IsAuthenticated 检查是否已认证
func IsAuthenticated(c *gin.Context) bool {
	_, exists := c.Get("user_id")
	return exists
}

// HasPermission 检查当前用户是否有权限
func HasPermission(c *gin.Context, permissionChecker auth.PermissionChecker, resource, action string) bool {
	userID := GetCurrentUserID(c)
	if userID == "" {
		return false
	}

	return permissionChecker.HasPermission(c.Request.Context(), userID, resource, action)
}

// HasRole 检查当前用户是否有角色
func HasRole(c *gin.Context, permissionChecker auth.PermissionChecker, roleId uint) bool {
	userID := GetCurrentUserID(c)
	if userID == "" {
		return false
	}

	return permissionChecker.HasRole(c.Request.Context(), userID, roleId)
}

// CurrentUser 当前用户信息
type CurrentUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Roles    []uint `json:"roles"`
}

// HasRole 检查是否有指定角色
func (u *CurrentUser) HasRole(roleId uint) bool {
	for _, role := range u.Roles {
		if role == roleId {
			return true
		}
	}
	return false
}

// IsAdmin 是否为管理员
func (u *CurrentUser) IsAdmin() bool {
	return u.HasRole(1)
}

// IsOperator 是否为操作员
func (u *CurrentUser) IsOperator() bool {
	return u.HasRole(1) || u.HasRole(2)
}

// String 字符串表示
func (u *CurrentUser) String() string {
	return u.Username + "(" + u.ID + ")"
}
