package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID           string         `json:"id" gorm:"primaryKey"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	Username     string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Email        string         `json:"email" gorm:"uniqueIndex;size:100;not null"`
	PasswordHash string         `json:"-" gorm:"size:255;not null"`
	FullName     string         `json:"full_name" gorm:"size:100"`
	Avatar       string         `json:"avatar" gorm:"size:255"`
	Status       Status         `json:"status" gorm:"size:20;default:active"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	// 移除GORM关联，改为手动管理
	Roles []Role `json:"roles" gorm:"-"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// SetPassword 设置密码
func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

// CheckPassword 验证密码
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// HasPermission 检查用户是否有指定权限
func (u *User) HasPermission(resource, action string) bool {
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Resource == resource && permission.Action == action {
				return true
			}
		}
	}
	return false
}

// Role 角色模型（字典表，保持自增ID）
type Role struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Name        string         `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Description string         `json:"description" gorm:"type:text"`
	// 移除GORM关联，改为手动管理
	Users       []User       `json:"users" gorm:"-"`
	Permissions []Permission `json:"permissions" gorm:"-"`
}

// TableName 指定表名
func (Role) TableName() string {
	return "roles"
}

// Permission 权限模型（字典表，保持自增ID）
type Permission struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Name        string         `json:"name" gorm:"uniqueIndex;size:100;not null"`
	Resource    string         `json:"resource" gorm:"size:50;not null"`
	Action      string         `json:"action" gorm:"size:50;not null"`
	Description string         `json:"description" gorm:"type:text"`
	// 移除GORM关联，改为手动管理
	Roles []Role `json:"roles" gorm:"-"`
}

// TableName 指定表名
func (Permission) TableName() string {
	return "permissions"
}

// UserRole 用户角色关联模型
type UserRole struct {
	UserID    int64     `json:"user_id" gorm:"primaryKey"`
	RoleID    uint      `json:"role_id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	// 移除GORM关联，改为手动管理
	User User `json:"user" gorm:"-"`
	Role Role `json:"role" gorm:"-"`
}

// TableName 指定表名
func (UserRole) TableName() string {
	return "user_roles"
}

// RolePermission 角色权限关联模型
type RolePermission struct {
	RoleID       uint      `json:"role_id" gorm:"primaryKey"`
	PermissionID uint      `json:"permission_id" gorm:"primaryKey"`
	CreatedAt    time.Time `json:"created_at"`
	// 移除GORM关联，改为手动管理
	Role       Role       `json:"role" gorm:"-"`
	Permission Permission `json:"permission" gorm:"-"`
}

// TableName 指定表名
func (RolePermission) TableName() string {
	return "role_permissions"
}
