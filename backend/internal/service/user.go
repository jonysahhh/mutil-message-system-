package service

import (
	"context"
	"fmt"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/utils"

	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	userRepo *repository.UserRepository
	db       *gorm.DB
}

// NewUserService 创建用户服务
func NewUserService(userRepo *repository.UserRepository, db *gorm.DB) *UserService {
	return &UserService{
		userRepo: userRepo,
		db:       db,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(ctx context.Context, user *model.User) error {
	// 验证用户数据
	if err := s.validateUser(user); err != nil {
		return err
	}

	// 检查用户名是否已存在
	exists, err := s.userRepo.Exists(ctx, "username", user.Username)
	if err != nil {
		return fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return fmt.Errorf("username already exists: %s", user.Username)
	}

	// 检查邮箱是否已存在
	exists, err = s.userRepo.Exists(ctx, "email", user.Email)
	if err != nil {
		return fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return fmt.Errorf("email already exists: %s", user.Email)
	}

	// 创建用户
	if err := s.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	logger.Info("Created user: %s", user.Username)
	return nil
}

// GetUser 获取用户
func (s *UserService) GetUser(ctx context.Context, id string) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	return user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(ctx context.Context, user *model.User) error {
	// 验证用户数据
	if err := s.validateUser(user); err != nil {
		return err
	}

	// 检查用户是否存在
	_, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// 更新用户
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	logger.Info("Updated user: %s", user.Username)
	return nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	// 检查用户是否存在
	_, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// 删除用户
	if err := s.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	logger.Info("Deleted user: %d", id)
	return nil
}

// GetUsers 获取用户列表
func (s *UserService) GetUsers(ctx context.Context, filter *UserFilter) ([]*model.User, int64, error) {
	if filter == nil {
		filter = &UserFilter{Page: 1, Size: 10}
	}

	// 计算偏移量
	offset := (filter.Page - 1) * filter.Size

	// 构建过滤条件
	filters := make(map[string]interface{})
	if filter.Username != "" {
		filters["username"] = filter.Username
	}
	if filter.Email != "" {
		filters["email"] = filter.Email
	}
	if filter.Status != "" {
		filters["status"] = filter.Status
	}

	users, total, err := s.userRepo.List(ctx, offset, filter.Size, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}

	return users, total, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context, userID string, oldPassword, newPassword string) error {
	// 获取用户
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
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
		return fmt.Errorf("failed to update password: %w", err)
	}

	logger.Info("Changed password for user: %s", user.Username)
	return nil
}

// validateUser 验证用户数据
func (s *UserService) validateUser(user *model.User) error {
	if user.Username == "" {
		return fmt.Errorf("username is required")
	}

	if len(user.Username) < 3 {
		return fmt.Errorf("username must be at least 3 characters")
	}

	if user.Email == "" {
		return fmt.Errorf("email is required")
	}

	if !utils.IsEmail(user.Email) {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

// UserFilter 用户过滤器
type UserFilter struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Status   string `json:"status"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}
