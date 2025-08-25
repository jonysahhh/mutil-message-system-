package repository

import (
	"context"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// UserRepository 用户仓库
type UserRepository struct {
	db        *gorm.DB
	preloader *PreloadHelper
}

// NewUserRepository 创建用户仓库
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db:        db,
		preloader: NewPreloadHelper(db),
	}
}

// Create 创建用户
func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID 根据ID获取用户
func (r *UserRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}

	// 手动加载角色
	if err := r.preloader.LoadUserRoles(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}

	// 手动加载角色
	if err := r.preloader.LoadUserRoles(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// GetByEmail 根据邮箱获取用户
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}

	// 手动加载角色
	if err := r.preloader.LoadUserRoles(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// Update 更新用户
func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete 删除用户
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}

// List 获取用户列表
func (r *UserRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	query := r.db.WithContext(ctx).Model(&model.User{})

	// 应用过滤条件
	for key, value := range filters {
		if value != nil && value != "" {
			switch key {
			case "username":
				query = query.Where("username LIKE ?", "%"+value.(string)+"%")
			case "email":
				query = query.Where("email LIKE ?", "%"+value.(string)+"%")
			case "status":
				query = query.Where("status = ?", value)
			}
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取数据
	var userList []model.User
	err := query.Offset(offset).Limit(limit).Find(&userList).Error
	if err != nil {
		return nil, 0, err
	}

	// 手动加载角色
	if err := r.preloader.LoadUsersRoles(ctx, userList); err != nil {
		return nil, 0, err
	}

	// 转换为指针切片
	for i := range userList {
		users = append(users, &userList[i])
	}

	return users, total, nil
}

// Exists 检查用户是否存在
func (r *UserRepository) Exists(ctx context.Context, field, value string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where(field+" = ?", value).Count(&count).Error
	return count > 0, err
}

// UpdateLastLogin 更新最后登录时间
func (r *UserRepository) UpdateLastLogin(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("last_login_at", gorm.Expr("NOW()")).Error
}

// GetUserRoles 获取用户角色
func (r *UserRepository) GetUserRoles(ctx context.Context, userID int64) ([]*model.Role, error) {
	var roles []*model.Role
	err := r.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error
	return roles, err
}

// AssignRole 分配角色
func (r *UserRepository) AssignRole(ctx context.Context, userID int64, roleID uint) error {
	userRole := &model.UserRole{
		UserID: userID,
		RoleID: roleID,
	}
	return r.db.WithContext(ctx).Create(userRole).Error
}

// RemoveRole 移除角色
func (r *UserRepository) RemoveRole(ctx context.Context, userID int64, roleID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&model.UserRole{}).Error
}

// 加载所有权限
func (r *UserRepository) GetAllPermissions(ctx context.Context) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.WithContext(ctx).Find(&permissions).Error
	return permissions, err
}

// 加载所有角色
func (r *UserRepository) GetAllRoles(ctx context.Context) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.WithContext(ctx).Find(&roles).Error
	return roles, err
}

// 获取所有角色权限关系
func (r *UserRepository) GetAllRolePermissions(ctx context.Context) ([]model.RolePermission, error) {
	var rolePermissions []model.RolePermission
	err := r.db.WithContext(ctx).Find(&rolePermissions).Error
	return rolePermissions, err
}
