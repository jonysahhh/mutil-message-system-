# RBAC权限控制系统设计文档

## 概述

本系统采用基于角色的访问控制（Role-Based Access Control, RBAC）模型，实现了灵活、可扩展的权限管理机制。通过用户-角色-权限的三层架构，确保系统的安全性和可维护性。

## 核心概念

### 1. 权限模型架构

```
用户(User) ←→ 角色(Role) ←→ 权限(Permission)
     ↓           ↓              ↓
  用户信息    角色定义        资源操作
```

### 2. 核心实体

#### 用户 (User)
- **ID**: 雪花ID，全局唯一
- **基本信息**: 用户名、邮箱、全名等
- **状态**: active/inactive/suspended
- **关联**: 通过用户角色表关联多个角色

#### 角色 (Role)
- **ID**: 自增ID（字典表）
- **名称**: 角色名称，如 admin、editor、viewer
- **描述**: 角色功能描述
- **关联**: 通过角色权限表关联多个权限

#### 权限 (Permission)
- **ID**: 自增ID（字典表）
- **名称**: 权限名称，如 message:create
- **资源**: 资源类型，如 message、user、channel
- **操作**: 操作类型，如 create、read、update、delete
- **描述**: 权限功能描述

## 数据库设计

### 1. 核心表结构

```sql
-- 用户表（雪花ID）
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 角色表（字典表，自增ID）
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 权限表（字典表，自增ID）
CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 用户角色关联表
CREATE TABLE user_roles (
    user_id BIGINT NOT NULL,
    role_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

-- 角色权限关联表
CREATE TABLE role_permissions (
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id)
);
```

### 2. 索引策略

```sql
-- 用户表索引
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_status ON users(status);

-- 关联表索引
CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX idx_role_permissions_role_id ON role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission_id ON role_permissions(permission_id);

-- 权限表复合索引
CREATE INDEX idx_permissions_resource_action ON permissions(resource, action);
```

## 权限定义规范

### 1. 权限命名规则

权限采用 `资源:操作` 的命名格式：

```
格式: {resource}:{action}
示例:
- message:create    # 创建消息
- message:read      # 读取消息
- message:update    # 更新消息
- message:delete    # 删除消息
- user:manage       # 管理用户
- channel:config    # 配置渠道
- system:admin      # 系统管理
```

### 2. 资源类型定义

```go
const (
    ResourceMessage   = "message"     // 消息管理
    ResourceUser      = "user"        // 用户管理
    ResourceRole      = "role"        // 角色管理
    ResourceChannel   = "channel"     // 渠道管理
    ResourceTemplate  = "template"    // 模板管理
    ResourceRouting   = "routing"     // 路由管理
    ResourceSystem    = "system"      // 系统管理
    ResourceAudit     = "audit"       // 审计日志
)
```

### 3. 操作类型定义

```go
const (
    ActionCreate  = "create"   // 创建
    ActionRead    = "read"     // 读取
    ActionUpdate  = "update"   // 更新
    ActionDelete  = "delete"   // 删除
    ActionManage  = "manage"   // 管理（包含所有操作）
    ActionConfig  = "config"   // 配置
    ActionAdmin   = "admin"    // 管理员操作
)
```

## 预定义角色体系

### 1. 系统管理员 (super_admin)
```json
{
  "name": "super_admin",
  "description": "系统超级管理员，拥有所有权限",
  "permissions": [
    "system:admin",
    "user:manage",
    "role:manage",
    "message:manage",
    "channel:manage",
    "template:manage",
    "routing:manage",
    "audit:read"
  ]
}
```

### 2. 管理员 (admin)
```json
{
  "name": "admin",
  "description": "系统管理员，负责日常管理",
  "permissions": [
    "message:manage",
    "channel:config",
    "template:manage",
    "routing:manage",
    "user:read",
    "audit:read"
  ]
}
```

### 3. 编辑者 (editor)
```json
{
  "name": "editor",
  "description": "内容编辑者，可以创建和编辑消息",
  "permissions": [
    "message:create",
    "message:read",
    "message:update",
    "template:read",
    "template:create",
    "channel:read"
  ]
}
```

### 4. 查看者 (viewer)
```json
{
  "name": "viewer",
  "description": "只读用户，只能查看信息",
  "permissions": [
    "message:read",
    "template:read",
    "channel:read"
  ]
}
```

## 核心实现

### 1. RBAC管理器

<augment_code_snippet path="mutil-message-system/backend/pkg/auth/rbac.go" mode="EXCERPT">
````go
// RBACManager RBAC权限管理器
type RBACManager struct {
    userRepo       repository.UserRepository
    roleRepo       repository.RoleRepository
    permissionRepo repository.PermissionRepository
    cache          cache.Cache
    logger         logger.Logger
}

// HasPermission 检查用户是否有指定权限
func (r *RBACManager) HasPermission(ctx context.Context, userID int64, resource, action string) (bool, error) {
    // 1. 从缓存获取用户权限
    cacheKey := fmt.Sprintf("user_permissions:%d", userID)
    if permissions, found := r.cache.Get(cacheKey); found {
        return r.checkPermissionInList(permissions.([]Permission), resource, action), nil
    }
    
    // 2. 从数据库查询用户权限
    permissions, err := r.GetUserPermissions(ctx, userID)
    if err != nil {
        return false, err
    }
    
    // 3. 缓存权限信息
    r.cache.Set(cacheKey, permissions, 15*time.Minute)
    
    // 4. 检查权限
    return r.checkPermissionInList(permissions, resource, action), nil
}
````
</augment_code_snippet>

### 2. 权限检查中间件

<augment_code_snippet path="mutil-message-system/backend/internal/middleware/auth.go" mode="EXCERPT">
````go
// RequirePermission 权限检查中间件
func RequirePermission(resource, action string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := GetCurrentUserID(c)
        if userID == 0 {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "未认证"})
            c.Abort()
            return
        }

        rbacManager := GetRBACManager(c)
        hasPermission, err := rbacManager.HasPermission(c.Request.Context(), userID, resource, action)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败"})
            c.Abort()
            return
        }

        if !hasPermission {
            c.JSON(http.StatusForbidden, gin.H{"error": "权限不足"})
            c.Abort()
            return
        }

        c.Next()
    }
}
````
</augment_code_snippet>

### 3. 路由权限配置

```go
// 消息管理路由
messageGroup := api.Group("/messages")
{
    messageGroup.GET("", middleware.RequirePermission("message", "read"), messageHandler.List)
    messageGroup.POST("", middleware.RequirePermission("message", "create"), messageHandler.Create)
    messageGroup.PUT("/:id", middleware.RequirePermission("message", "update"), messageHandler.Update)
    messageGroup.DELETE("/:id", middleware.RequirePermission("message", "delete"), messageHandler.Delete)
}

// 用户管理路由
userGroup := api.Group("/users")
{
    userGroup.GET("", middleware.RequirePermission("user", "read"), userHandler.List)
    userGroup.POST("", middleware.RequirePermission("user", "create"), userHandler.Create)
    userGroup.PUT("/:id", middleware.RequirePermission("user", "update"), userHandler.Update)
    userGroup.DELETE("/:id", middleware.RequirePermission("user", "delete"), userHandler.Delete)
}
```

## 性能优化策略

### 1. 权限缓存机制

```go
// 缓存策略
type PermissionCache struct {
    UserPermissions map[int64][]Permission `json:"user_permissions"`
    RolePermissions map[uint][]Permission  `json:"role_permissions"`
    TTL            time.Duration           `json:"ttl"`
}

// 缓存键设计
const (
    UserPermissionKey = "user_permissions:%d"     // 用户权限缓存
    RolePermissionKey = "role_permissions:%d"     // 角色权限缓存
    UserRoleKey       = "user_roles:%d"           // 用户角色缓存
)
```

### 2. 批量权限检查

```go
// BatchCheckPermissions 批量检查权限
func (r *RBACManager) BatchCheckPermissions(ctx context.Context, userID int64, checks []PermissionCheck) (map[string]bool, error) {
    permissions, err := r.GetUserPermissions(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    results := make(map[string]bool)
    for _, check := range checks {
        key := fmt.Sprintf("%s:%s", check.Resource, check.Action)
        results[key] = r.checkPermissionInList(permissions, check.Resource, check.Action)
    }
    
    return results, nil
}
```

### 3. 权限预加载

```go
// PreloadUserPermissions 预加载用户权限
func (r *RBACManager) PreloadUserPermissions(ctx context.Context, userIDs []int64) error {
    for _, userID := range userIDs {
        go func(uid int64) {
            permissions, err := r.GetUserPermissions(ctx, uid)
            if err == nil {
                cacheKey := fmt.Sprintf(UserPermissionKey, uid)
                r.cache.Set(cacheKey, permissions, 15*time.Minute)
            }
        }(userID)
    }
    return nil
}
```

## 安全特性

### 1. 权限继承

```go
// 权限继承规则
const (
    ManagePermission = "manage"  // manage权限包含所有子权限
    AdminPermission  = "admin"   // admin权限包含所有管理权限
)

// checkPermissionInheritance 检查权限继承
func (r *RBACManager) checkPermissionInheritance(permissions []Permission, resource, action string) bool {
    for _, perm := range permissions {
        if perm.Resource == resource {
            // 精确匹配
            if perm.Action == action {
                return true
            }
            // 管理权限包含所有操作
            if perm.Action == ManagePermission {
                return true
            }
        }
        // 系统管理员权限
        if perm.Resource == "system" && perm.Action == AdminPermission {
            return true
        }
    }
    return false
}
```

### 2. 权限审计

```go
// LogPermissionCheck 记录权限检查
func (r *RBACManager) LogPermissionCheck(ctx context.Context, userID int64, resource, action string, granted bool) {
    auditLog := &model.AuditLog{
        UserID:     &userID,
        Action:     "permission_check",
        Resource:   "rbac",
        ResourceID: fmt.Sprintf("%s:%s", resource, action),
        NewValues: map[string]interface{}{
            "granted": granted,
            "resource": resource,
            "action": action,
        },
        IPAddress: GetClientIP(ctx),
        UserAgent: GetUserAgent(ctx),
    }
    
    r.auditRepo.Create(ctx, auditLog)
}
```

### 3. 动态权限更新

```go
// RefreshUserPermissions 刷新用户权限缓存
func (r *RBACManager) RefreshUserPermissions(ctx context.Context, userID int64) error {
    // 清除缓存
    cacheKey := fmt.Sprintf(UserPermissionKey, userID)
    r.cache.Delete(cacheKey)
    
    // 重新加载权限
    _, err := r.GetUserPermissions(ctx, userID)
    return err
}

// RefreshRolePermissions 刷新角色权限缓存
func (r *RBACManager) RefreshRolePermissions(ctx context.Context, roleID uint) error {
    // 清除角色权限缓存
    roleCacheKey := fmt.Sprintf(RolePermissionKey, roleID)
    r.cache.Delete(roleCacheKey)
    
    // 清除相关用户权限缓存
    users, err := r.userRepo.GetUsersByRole(ctx, roleID)
    if err != nil {
        return err
    }
    
    for _, user := range users {
        userCacheKey := fmt.Sprintf(UserPermissionKey, user.ID)
        r.cache.Delete(userCacheKey)
    }
    
    return nil
}
```

## 使用示例

### 1. 权限检查

```go
// 在Handler中检查权限
func (h *MessageHandler) CreateMessage(c *gin.Context) {
    userID := middleware.GetCurrentUserID(c)
    
    // 检查创建权限
    rbac := middleware.GetRBACManager(c)
    hasPermission, err := rbac.HasPermission(c.Request.Context(), userID, "message", "create")
    if err != nil || !hasPermission {
        c.JSON(http.StatusForbidden, gin.H{"error": "权限不足"})
        return
    }
    
    // 执行业务逻辑
    // ...
}
```

### 2. 角色管理

```go
// 分配角色
func (s *UserService) AssignRole(ctx context.Context, userID int64, roleID uint) error {
    // 检查管理权限
    if !s.rbac.HasPermission(ctx, currentUserID, "user", "manage") {
        return errors.New("权限不足")
    }
    
    // 分配角色
    err := s.userRepo.AssignRole(ctx, userID, roleID)
    if err != nil {
        return err
    }
    
    // 刷新权限缓存
    return s.rbac.RefreshUserPermissions(ctx, userID)
}
```

### 3. 权限初始化

```go
// InitializeRBAC 初始化RBAC系统
func InitializeRBAC(ctx context.Context, rbac *RBACManager) error {
    // 创建基础权限
    permissions := []Permission{
        {Resource: "message", Action: "create", Name: "message:create"},
        {Resource: "message", Action: "read", Name: "message:read"},
        {Resource: "message", Action: "update", Name: "message:update"},
        {Resource: "message", Action: "delete", Name: "message:delete"},
        // ... 更多权限
    }
    
    for _, perm := range permissions {
        if err := rbac.CreatePermission(ctx, &perm); err != nil {
            return err
        }
    }
    
    // 创建基础角色
    roles := []Role{
        {Name: "super_admin", Description: "系统超级管理员"},
        {Name: "admin", Description: "系统管理员"},
        {Name: "editor", Description: "编辑者"},
        {Name: "viewer", Description: "查看者"},
    }
    
    for _, role := range roles {
        if err := rbac.CreateRole(ctx, &role); err != nil {
            return err
        }
    }
    
    return nil
}
```

## 最佳实践

### 1. 权限设计原则
- **最小权限原则**: 用户只获得完成工作所需的最小权限
- **职责分离**: 不同角色承担不同职责，避免权限过度集中
- **权限继承**: 合理使用权限继承，简化权限管理
- **定期审查**: 定期审查和清理不必要的权限

### 2. 性能优化建议
- **缓存策略**: 合理使用缓存，减少数据库查询
- **批量操作**: 批量检查权限，提高效率
- **异步处理**: 权限变更时异步刷新缓存
- **索引优化**: 为权限查询创建合适的索引

### 3. 安全建议
- **权限审计**: 记录所有权限操作，便于审计
- **动态更新**: 支持动态更新权限，无需重启服务
- **异常处理**: 权限检查失败时的安全处理
- **防护机制**: 防止权限绕过和提权攻击

通过以上设计，本系统实现了一个完整、安全、高效的RBAC权限控制系统，能够满足企业级应用的权限管理需求。
