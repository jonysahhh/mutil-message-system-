package auth

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
)

// PermissionManager 权限管理器
type PermissionManager struct {
	permissions map[uint]*Permission
	roles       map[uint]*Role
	userRoles   map[string][]uint
	mutex       sync.RWMutex
}

// Permission 权限定义
type Permission struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	Description string `json:"description"`
}

// Role 角色定义
type Role struct {
	ID          uint          `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Permissions []*Permission `json:"permissions"`
}

// NewPermissionManager 创建权限管理器
func NewPermissionManager() *PermissionManager {
	return &PermissionManager{
		permissions: make(map[uint]*Permission),
		roles:       make(map[uint]*Role),
		userRoles:   make(map[string][]uint),
	}
}

// GetAll 获取所有权限
func (pm *PermissionManager) GetAll(ctx context.Context) ([]model.Permission, error) {
	var permissions []model.Permission
	for _, perm := range pm.permissions {
		permissions = append(permissions, model.Permission{
			ID:          perm.ID,
			Name:        perm.Name,
			Resource:    perm.Resource,
			Action:      perm.Action,
			Description: perm.Description,
		})
	}
	return permissions, nil
}

// LoadPermissions 加载权限
func (pm *PermissionManager) LoadPermissions(permissions []model.Permission) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	pm.permissions = make(map[uint]*Permission)
	for _, perm := range permissions {
		pm.permissions[perm.ID] = &Permission{
			ID:          perm.ID,
			Name:        perm.Name,
			Resource:    perm.Resource,
			Action:      perm.Action,
			Description: perm.Description,
		}
	}

	logger.Info("Loaded %d permissions", len(permissions))
}

// LoadRoles 加载角色
func (pm *PermissionManager) LoadRoles(roles []model.Role) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	pm.roles = make(map[uint]*Role)
	for _, role := range roles {
		pm.roles[role.ID] = &Role{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		}
	}

	logger.Info("Loaded %d roles", len(roles))
}

// LoadRolePermissions 加载角色权限关系
func (pm *PermissionManager) LoadRolePermissions(rolePermissions []model.RolePermission) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	for _, rp := range rolePermissions {
		pm.roles[rp.RoleID].Permissions = append(pm.roles[rp.RoleID].Permissions, pm.permissions[rp.PermissionID])
	}

}

// GetAllRoles 获取所有角色
func (pm *PermissionManager) GetAllRoles(ctx context.Context) ([]model.Role, error) {
	var roles []model.Role
	for _, role := range pm.roles {
		var permissions []model.Permission
		for _, perm := range role.Permissions {
			permissions = append(permissions, model.Permission{
				ID:          perm.ID,
				Name:        perm.Name,
				Resource:    perm.Resource,
				Action:      perm.Action,
				Description: perm.Description,
			})
		}
		roles = append(roles, model.Role{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permissions: permissions,
		})
	}
	return roles, nil
}

// LoadUserRoles 加载用户角色
func (pm *PermissionManager) LoadUserRoles(users []*model.User) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	pm.userRoles = make(map[string][]uint)
	for _, user := range users {
		var roleIDs []uint
		for _, role := range user.Roles {
			roleIDs = append(roleIDs, role.ID)
		}
		pm.userRoles[user.ID] = roleIDs
	}

	logger.Info("Loaded user roles for %d users", len(users))
}

// HasPermission 检查用户是否有指定权限
func (pm *PermissionManager) HasPermission(userID string, resource, action string) bool {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	// 获取用户角色
	userRoles, exists := pm.userRoles[userID]
	if !exists {
		return false
	}

	// 检查每个角色的权限
	for _, roleID := range userRoles {
		role, exists := pm.roles[roleID]
		if !exists {
			continue
		}

		// 检查角色是否有指定权限
		for _, perm := range role.Permissions {
			if pm.matchPermission(*perm, resource, action) {
				return true
			}
		}
	}

	return false
}

// HasRole 检查用户是否有指定角色
func (pm *PermissionManager) HasRole(userID string, roleId uint) bool {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	userRoles, exists := pm.userRoles[userID]
	if !exists {
		return false
	}

	for _, roleID := range userRoles {
		if roleID == roleId {
			return true
		}
	}

	return false
}

// HasAnyRole 检查用户是否有任意指定角色
func (pm *PermissionManager) HasAnyRole(userID string, roleIDs []uint) bool {
	for _, roleID := range roleIDs {
		if pm.HasRole(userID, roleID) {
			return true
		}
	}
	return false
}

// GetUserPermissions 获取用户所有权限
func (pm *PermissionManager) GetUserPermissions(ctx context.Context, userID string) []Permission {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	var permissions []Permission
	permissionMap := make(map[string]bool)

	// 获取用户角色
	userRoles, exists := pm.userRoles[userID]
	if !exists {
		return permissions
	}

	// 收集所有权限
	for _, roleID := range userRoles {
		role, exists := pm.roles[roleID]
		if !exists {
			continue
		}

		for _, perm := range role.Permissions {
			if !permissionMap[perm.Name] {
				permissions = append(permissions, *perm)
				permissionMap[perm.Name] = true
			}
		}
	}

	return permissions
}

// GetUserRoles 获取用户角色
func (pm *PermissionManager) GetUserRoles(userID string) []uint {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	userRoles, exists := pm.userRoles[userID]
	if !exists {
		return nil
	}

	// 返回副本
	roles := make([]uint, len(userRoles))
	copy(roles, userRoles)
	return roles
}

// AddUserRole 添加用户角色
func (pm *PermissionManager) AddUserRole(userID string, roleId uint) error {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	// 检查角色是否存在
	if _, exists := pm.roles[roleId]; !exists {
		return fmt.Errorf("role %d does not exist", roleId)
	}

	// 获取用户当前角色
	userRoles, exists := pm.userRoles[userID]
	if !exists {
		userRoles = []uint{}
	}

	// 检查是否已有该角色
	for _, role := range userRoles {
		if role == roleId {
			return nil // 已存在，无需添加
		}
	}

	// 添加角色
	pm.userRoles[userID] = append(userRoles, roleId)
	return nil
}

// RemoveUserRole 移除用户角色
func (pm *PermissionManager) RemoveUserRole(userID string, roleId uint) error {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	userRoles, exists := pm.userRoles[userID]
	if !exists {
		return nil // 用户没有角色，无需移除
	}

	// 查找并移除角色
	for i, role := range userRoles {
		if role == roleId {
			pm.userRoles[userID] = append(userRoles[:i], userRoles[i+1:]...)
			return nil
		}
	}

	return nil // 角色不存在，无需移除
}

// RemoveUserRole 移除用户全部角色
func (pm *PermissionManager) RemoveUserAllRole(userID string) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	delete(pm.userRoles, userID)
}

// ValidatePermission 验证权限格式
func (pm *PermissionManager) ValidatePermission(resource, action string) error {
	if resource == "" {
		return fmt.Errorf("resource cannot be empty")
	}
	if action == "" {
		return fmt.Errorf("action cannot be empty")
	}

	// 验证资源和动作格式
	if !isValidIdentifier(resource) {
		return fmt.Errorf("invalid resource format: %s", resource)
	}
	if !isValidIdentifier(action) {
		return fmt.Errorf("invalid action format: %s", action)
	}

	return nil
}

// matchPermission 匹配权限
func (pm *PermissionManager) matchPermission(perm Permission, resource, action string) bool {
	// 精确匹配
	if perm.Resource == resource && perm.Action == action {
		return true
	}

	// 通配符匹配
	if perm.Resource == "*" || perm.Action == "*" {
		return true
	}

	// 前缀匹配
	if strings.HasSuffix(perm.Resource, "*") {
		prefix := strings.TrimSuffix(perm.Resource, "*")
		if strings.HasPrefix(resource, prefix) && perm.Action == action {
			return true
		}
	}

	return false
}

// isValidIdentifier 验证标识符格式
func isValidIdentifier(identifier string) bool {
	if identifier == "" || identifier == "*" {
		return true
	}

	// 简单验证：只允许字母、数字、下划线和点
	for _, char := range identifier {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '.') {
			return false
		}
	}

	return true
}

// PermissionChecker 权限检查器接口
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID string, resource, action string) bool
	HasRole(ctx context.Context, userID string, roleId uint) bool
	GetUserPermissions(ctx context.Context, userID string) []Permission
}

// DefaultPermissionChecker 默认权限检查器
type DefaultPermissionChecker struct {
	manager *PermissionManager
}

// NewDefaultPermissionChecker 创建默认权限检查器
func NewDefaultPermissionChecker(manager *PermissionManager) *DefaultPermissionChecker {
	return &DefaultPermissionChecker{
		manager: manager,
	}
}

// HasPermission 检查权限
func (c *DefaultPermissionChecker) HasPermission(ctx context.Context, userID string, resource, action string) bool {
	return c.manager.HasPermission(userID, resource, action)
}

// HasRole 检查角色
func (c *DefaultPermissionChecker) HasRole(ctx context.Context, userID string, roleId uint) bool {
	return c.manager.HasRole(userID, roleId)
}

// GetUserPermissions 获取用户权限
func (c *DefaultPermissionChecker) GetUserPermissions(ctx context.Context, userID string) []Permission {
	return c.manager.GetUserPermissions(ctx, userID)
}

// PermissionError 权限错误
type PermissionError struct {
	UserID   int64  `json:"user_id"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
	Message  string `json:"message"`
}

// Error 实现error接口
func (e *PermissionError) Error() string {
	return fmt.Sprintf("permission denied for user %d: %s.%s - %s", e.UserID, e.Resource, e.Action, e.Message)
}

// NewPermissionError 创建权限错误
func NewPermissionError(userID int64, resource, action, message string) *PermissionError {
	return &PermissionError{
		UserID:   userID,
		Resource: resource,
		Action:   action,
		Message:  message,
	}
}
