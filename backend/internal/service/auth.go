package service

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/auth"

	"gorm.io/gorm"
)

// AuthService 认证服务
type AuthService struct {
	userRepo          *repository.UserRepository
	jwtManager        *auth.JWTManager
	permissionManager *auth.PermissionManager
	db                *gorm.DB
}

// NewAuthService 创建认证服务
func NewAuthService(
	userRepo *repository.UserRepository,
	jwtManager *auth.JWTManager,
	permissionManager *auth.PermissionManager,
	db *gorm.DB,
) *AuthService {
	service := &AuthService{
		userRepo:          userRepo,
		jwtManager:        jwtManager,
		permissionManager: permissionManager,
		db:                db,
	}

	// 初始化权限数据
	if err := service.loadPermissionData(); err != nil {
		logger.Error("Failed to load permission data: %v", err)
	}

	return service
}

// Login 用户登录
func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	// 查找用户
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warn("Login attempt with non-existent username: %s", username)
			return nil, fmt.Errorf("invalid username or password")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// 检查用户状态
	if user.Status != model.StatusActive {
		logger.Warn("Login attempt with inactive user: %s", username)
		return nil, fmt.Errorf("user account is not active")
	}

	// 验证密码
	if !user.CheckPassword(password) {
		logger.Warn("Invalid password for user: %s", username)
		return nil, fmt.Errorf("invalid username or password")
	}

	// 生成JWT令牌
	token, err := s.jwtManager.GenerateToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	if err := s.userRepo.Update(ctx, user); err != nil {
		logger.Error("Failed to update last login time for user %s: %v", username, err)
	}

	// 获取令牌过期时间
	expiresAt, _ := s.jwtManager.GetTokenExpireTime(token)

	result := &LoginResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User: &UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			FullName: user.FullName,
			Avatar:   user.Avatar,
			Status:   user.Status,
		},
	}

	// 添加用户角色
	result.User.Roles = append(result.User.Roles, user.Roles...)

	logger.Info("User %s logged in successfully", username)

	// 用户添加到权限管理器
	for _, role := range user.Roles {
		s.permissionManager.AddUserRole(user.ID, role.ID)
	}

	return result, nil
}

// Logout 用户登出
func (s *AuthService) Logout(ctx context.Context) error {
	userId := ctx.Value("user_id")
	if userId == nil {
		return fmt.Errorf("user_id is nil")
	}
	userIdInt := userId.(string)
	userName := ctx.Value("username")
	if userName == nil {
		return fmt.Errorf("username is nil")
	}
	userNameStr := userName.(string)

	//TODO  这里可以将令牌加入黑名单
	// 简化实现中暂时跳过
	s.permissionManager.RemoveUserAllRole(userIdInt)

	logger.Info("User %s logged out", userNameStr)
	return nil
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(ctx context.Context, token string) (*RefreshResult, error) {
	// 刷新令牌
	newToken, err := s.jwtManager.RefreshToken(token)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// 获取新令牌过期时间
	expiresAt, _ := s.jwtManager.GetTokenExpireTime(newToken)

	result := &RefreshResult{
		Token:     newToken,
		ExpiresAt: expiresAt,
	}

	logger.Debug("Token refreshed successfully")
	return result, nil
}

// ValidateToken 验证令牌
func (s *AuthService) ValidateToken(ctx context.Context, token string) (*TokenValidationResult, error) {
	// 验证令牌
	claims, err := s.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// 检查用户状态
	if user.Status != model.StatusActive {
		return nil, fmt.Errorf("user account is not active")
	}

	result := &TokenValidationResult{
		Valid: true,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			FullName: user.FullName,
			Avatar:   user.Avatar,
			Status:   user.Status,
		},
		ExpiresAt: claims.ExpiresAt.Time,
	}

	// 添加用户角色
	result.User.Roles = append(result.User.Roles, user.Roles...)

	return result, nil
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(ctx context.Context, userID string, oldPassword, newPassword string) error {
	// 获取用户
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// 验证旧密码
	if !user.CheckPassword(oldPassword) {
		return fmt.Errorf("invalid old password")
	}

	// 设置新密码
	if err := user.SetPassword(newPassword); err != nil {
		return fmt.Errorf("failed to set new password: %w", err)
	}

	// 更新用户
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	logger.Info("Password changed for user %s", user.Username)
	return nil
}

// GetUserPermissions 获取用户权限
func (s *AuthService) GetUserPermissions(ctx context.Context, userID string) ([]auth.Permission, error) {
	return s.permissionManager.GetUserPermissions(ctx, userID), nil
}

// HasPermission 检查用户权限
func (s *AuthService) HasPermission(ctx context.Context, userID string, resource, action string) bool {
	return s.permissionManager.HasPermission(userID, resource, action)
}

// HasRole 检查用户角色
func (s *AuthService) HasRole(ctx context.Context, userID string, roleId uint) bool {
	return s.permissionManager.HasRole(userID, roleId)
}

// GetPermissionManager 获取权限管理器
func (s *AuthService) GetPermissionManager() *auth.PermissionManager {
	return s.permissionManager
}

// loadPermissionData 加载权限数据
func (s *AuthService) loadPermissionData() error {
	// 1. 从数据库加载权限
	permissions, err := s.userRepo.GetAllPermissions(context.Background())
	if err != nil {
		return fmt.Errorf("failed to load permissions: %w", err)
	}
	s.permissionManager.LoadPermissions(permissions)

	// 2. 从数据库加载角色（包含权限关系）
	roles, err := s.userRepo.GetAllRoles(context.Background())
	if err != nil {
		return fmt.Errorf("failed to load roles: %w", err)
	}
	s.permissionManager.LoadRoles(roles)

	// 3. 从数据库加载角色权限关系
	rolePermissions, err := s.userRepo.GetAllRolePermissions(context.Background())
	if err != nil {
		return fmt.Errorf("failed to load role permissions: %w", err)
	}
	s.permissionManager.LoadRolePermissions(rolePermissions)

	return nil
}

// ReloadPermissions 重新加载权限数据
func (s *AuthService) ReloadPermissions(ctx context.Context) error {
	return s.loadPermissionData()
}

// LoginResult 登录结果
type LoginResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      *UserInfo `json:"user"`
}

// RefreshResult 刷新结果
type RefreshResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// TokenValidationResult 令牌验证结果
type TokenValidationResult struct {
	Valid     bool      `json:"valid"`
	User      UserInfo  `json:"user"`
	ExpiresAt time.Time `json:"expires_at"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       string       `json:"id"`
	Username string       `json:"username"`
	Email    string       `json:"email"`
	FullName string       `json:"full_name"`
	Avatar   string       `json:"avatar"`
	Status   model.Status `json:"status"`
	Roles    []model.Role `json:"roles"`
}
