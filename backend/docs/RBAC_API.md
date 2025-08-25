# RBAC API接口文档

## 概述

本文档详细描述了RBAC权限管理系统的API接口，包括用户管理、角色管理、权限管理等核心功能。

## 认证机制

### JWT Token认证

所有API请求都需要在Header中携带JWT Token：

```http
Authorization: Bearer <jwt_token>
```

### Token结构

```json
{
  "user_id": 123456789,
  "username": "admin",
  "roles": ["admin", "editor"],
  "exp": 1640995200,
  "iat": 1640908800
}
```

## 用户管理API

### 1. 获取用户列表

```http
GET /api/v1/users
Authorization: Bearer <token>
```

**权限要求**: `user:read`

**查询参数**:
```json
{
  "page": 1,
  "size": 20,
  "status": "active",
  "role": "admin",
  "search": "username or email"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 123456789,
        "username": "admin",
        "email": "admin@example.com",
        "full_name": "系统管理员",
        "status": "active",
        "roles": [
          {
            "id": 1,
            "name": "admin",
            "description": "系统管理员"
          }
        ],
        "created_at": "2024-01-01T00:00:00Z",
        "last_login_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "size": 20
  }
}
```

### 2. 创建用户

```http
POST /api/v1/users
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `user:create`

**请求体**:
```json
{
  "username": "newuser",
  "email": "newuser@example.com",
  "password": "password123",
  "full_name": "新用户",
  "status": "active",
  "role_ids": [2, 3]
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "用户创建成功",
  "data": {
    "id": 123456790,
    "username": "newuser",
    "email": "newuser@example.com",
    "full_name": "新用户",
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

### 3. 更新用户

```http
PUT /api/v1/users/{id}
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `user:update`

**请求体**:
```json
{
  "full_name": "更新的用户名",
  "status": "inactive",
  "role_ids": [2]
}
```

### 4. 删除用户

```http
DELETE /api/v1/users/{id}
Authorization: Bearer <token>
```

**权限要求**: `user:delete`

### 5. 分配角色

```http
POST /api/v1/users/{id}/roles
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `user:manage`

**请求体**:
```json
{
  "role_ids": [1, 2, 3]
}
```

### 6. 移除角色

```http
DELETE /api/v1/users/{id}/roles/{role_id}
Authorization: Bearer <token>
```

**权限要求**: `user:manage`

## 角色管理API

### 1. 获取角色列表

```http
GET /api/v1/roles
Authorization: Bearer <token>
```

**权限要求**: `role:read`

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "admin",
      "description": "系统管理员",
      "permissions": [
        {
          "id": 1,
          "name": "user:manage",
          "resource": "user",
          "action": "manage",
          "description": "用户管理"
        }
      ],
      "user_count": 5,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### 2. 创建角色

```http
POST /api/v1/roles
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `role:create`

**请求体**:
```json
{
  "name": "editor",
  "description": "编辑者",
  "permission_ids": [2, 3, 4]
}
```

### 3. 更新角色

```http
PUT /api/v1/roles/{id}
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `role:update`

### 4. 删除角色

```http
DELETE /api/v1/roles/{id}
Authorization: Bearer <token>
```

**权限要求**: `role:delete`

### 5. 分配权限

```http
POST /api/v1/roles/{id}/permissions
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `role:manage`

**请求体**:
```json
{
  "permission_ids": [1, 2, 3, 4, 5]
}
```

## 权限管理API

### 1. 获取权限列表

```http
GET /api/v1/permissions
Authorization: Bearer <token>
```

**权限要求**: `permission:read`

**查询参数**:
```json
{
  "resource": "message",
  "action": "create",
  "page": 1,
  "size": 50
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "message:create",
        "resource": "message",
        "action": "create",
        "description": "创建消息",
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "size": 50
  }
}
```

### 2. 创建权限

```http
POST /api/v1/permissions
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `permission:create`

**请求体**:
```json
{
  "name": "message:export",
  "resource": "message",
  "action": "export",
  "description": "导出消息"
}
```

### 3. 权限检查

```http
POST /api/v1/permissions/check
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**:
```json
{
  "user_id": 123456789,
  "checks": [
    {
      "resource": "message",
      "action": "create"
    },
    {
      "resource": "user",
      "action": "read"
    }
  ]
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message:create": true,
    "user:read": false
  }
}
```

### 4. 获取用户权限

```http
GET /api/v1/users/{id}/permissions
Authorization: Bearer <token>
```

**权限要求**: `user:read`

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 123456789,
    "permissions": [
      {
        "id": 1,
        "name": "message:create",
        "resource": "message",
        "action": "create",
        "description": "创建消息",
        "granted_by_role": "editor"
      }
    ],
    "roles": [
      {
        "id": 2,
        "name": "editor",
        "description": "编辑者"
      }
    ]
  }
}
```

## 审计日志API

### 1. 获取审计日志

```http
GET /api/v1/audit-logs
Authorization: Bearer <token>
```

**权限要求**: `audit:read`

**查询参数**:
```json
{
  "user_id": 123456789,
  "action": "permission_check",
  "resource": "rbac",
  "start_time": "2024-01-01T00:00:00Z",
  "end_time": "2024-01-15T23:59:59Z",
  "page": 1,
  "size": 20
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 987654321,
        "user_id": 123456789,
        "user": {
          "username": "admin",
          "email": "admin@example.com"
        },
        "action": "permission_check",
        "resource": "rbac",
        "resource_id": "message:create",
        "old_values": null,
        "new_values": {
          "granted": true,
          "resource": "message",
          "action": "create"
        },
        "ip_address": "192.168.1.100",
        "user_agent": "Mozilla/5.0...",
        "created_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 1000,
    "page": 1,
    "size": 20
  }
}
```

## 系统管理API

### 1. 权限缓存管理

```http
POST /api/v1/system/cache/refresh
Authorization: Bearer <token>
Content-Type: application/json
```

**权限要求**: `system:admin`

**请求体**:
```json
{
  "type": "user_permissions",
  "target_id": 123456789
}
```

### 2. 权限统计

```http
GET /api/v1/system/permissions/stats
Authorization: Bearer <token>
```

**权限要求**: `system:admin`

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_users": 100,
    "total_roles": 5,
    "total_permissions": 50,
    "active_users": 85,
    "permission_checks_today": 1500,
    "top_permissions": [
      {
        "permission": "message:read",
        "usage_count": 500
      }
    ]
  }
}
```

### 3. 系统初始化

```http
POST /api/v1/system/initialize
Authorization: Bearer <token>
```

**权限要求**: `system:admin`

**说明**: 初始化系统基础权限和角色

## 错误码说明

| 错误码 | 说明 | HTTP状态码 |
|--------|------|------------|
| 200 | 成功 | 200 |
| 400 | 请求参数错误 | 400 |
| 401 | 未认证 | 401 |
| 403 | 权限不足 | 403 |
| 404 | 资源不存在 | 404 |
| 409 | 资源冲突 | 409 |
| 500 | 服务器内部错误 | 500 |

## 权限矩阵

| 资源 | 操作 | 权限名称 | 说明 |
|------|------|----------|------|
| user | create | user:create | 创建用户 |
| user | read | user:read | 查看用户 |
| user | update | user:update | 更新用户 |
| user | delete | user:delete | 删除用户 |
| user | manage | user:manage | 管理用户（包含所有操作） |
| role | create | role:create | 创建角色 |
| role | read | role:read | 查看角色 |
| role | update | role:update | 更新角色 |
| role | delete | role:delete | 删除角色 |
| role | manage | role:manage | 管理角色 |
| permission | create | permission:create | 创建权限 |
| permission | read | permission:read | 查看权限 |
| permission | update | permission:update | 更新权限 |
| permission | delete | permission:delete | 删除权限 |
| message | create | message:create | 创建消息 |
| message | read | message:read | 查看消息 |
| message | update | message:update | 更新消息 |
| message | delete | message:delete | 删除消息 |
| message | manage | message:manage | 管理消息 |
| channel | config | channel:config | 配置渠道 |
| channel | read | channel:read | 查看渠道 |
| template | create | template:create | 创建模板 |
| template | read | template:read | 查看模板 |
| template | update | template:update | 更新模板 |
| template | delete | template:delete | 删除模板 |
| audit | read | audit:read | 查看审计日志 |
| system | admin | system:admin | 系统管理 |

## 使用示例

### JavaScript/TypeScript

```typescript
// 权限检查
async function checkPermission(resource: string, action: string): Promise<boolean> {
  const response = await fetch('/api/v1/permissions/check', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${getToken()}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      checks: [{ resource, action }]
    })
  });
  
  const result = await response.json();
  return result.data[`${resource}:${action}`];
}

// 使用示例
if (await checkPermission('message', 'create')) {
  // 显示创建消息按钮
  showCreateButton();
}
```

### Go客户端

```go
// 权限检查客户端
type RBACClient struct {
    baseURL string
    token   string
    client  *http.Client
}

func (c *RBACClient) CheckPermission(resource, action string) (bool, error) {
    payload := map[string]interface{}{
        "checks": []map[string]string{
            {"resource": resource, "action": action},
        },
    }
    
    resp, err := c.post("/api/v1/permissions/check", payload)
    if err != nil {
        return false, err
    }
    
    var result struct {
        Data map[string]bool `json:"data"`
    }
    
    if err := json.Unmarshal(resp, &result); err != nil {
        return false, err
    }
    
    return result.Data[resource+":"+action], nil
}
```

通过以上API接口，可以完整地管理RBAC权限系统，实现用户、角色、权限的增删改查，以及权限检查、审计日志等功能。
