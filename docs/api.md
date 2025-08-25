# Multi-Channel Message System API Documentation

## 概述

多渠道消息转发系统提供RESTful API，支持消息发送、渠道管理、模板管理、用户管理等功能。

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Bearer Token
- **内容类型**: `application/json`
- **字符编码**: UTF-8

## 认证

### 登录

```http
POST /auth/login
```

**请求体**:
```json
{
  "username": "string",
  "password": "string"
}
```

**响应**:
```json
{
  "success": true,
  "code": 200,
  "message": "Success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2023-12-31T23:59:59Z",
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "full_name": "Administrator",
      "roles": ["admin"]
    }
  }
}
```

### 登出

```http
POST /auth/logout
Authorization: Bearer <token>
```

### 刷新令牌

```http
POST /auth/refresh
Authorization: Bearer <token>
```

## 消息管理

### 发送单条消息

```http
POST /messages
```

**请求体**:
```json
{
  "title": "消息标题",
  "content": "消息内容",
  "content_type": "text",
  "recipient": "user@example.com",
  "source": "api",
  "priority": "medium",
  "channel_type": "email",
  "template_id": 1,
  "variables": {
    "name": "张三",
    "code": "123456"
  },
  "scheduled_at": "2023-12-31T10:00:00Z",
  "metadata": {
    "campaign_id": "campaign_001"
  }
}
```

**响应**:
```json
{
  "success": true,
  "code": 200,
  "message": "Message queued successfully",
  "data": {
    "message_id": "msg_1234567890",
    "status": "queued"
  }
}
```

### 批量发送消息

```http
POST /messages/batch
```

**请求体**:
```json
{
  "messages": [
    {
      "title": "消息1",
      "content": "内容1",
      "recipient": "user1@example.com"
    },
    {
      "title": "消息2",
      "content": "内容2",
      "recipient": "user2@example.com"
    }
  ],
  "common": {
    "source": "batch_api",
    "priority": "medium",
    "channel_type": "email"
  }
}
```

### 获取消息列表

```http
GET /messages?page=1&size=10&status=sent&channel_type=email&source=api&start_time=2023-01-01T00:00:00Z&end_time=2023-12-31T23:59:59Z
Authorization: Bearer <token>
```

**响应**:
```json
{
  "success": true,
  "code": 200,
  "message": "Success",
  "data": {
    "items": [
      {
        "id": "msg_1234567890",
        "title": "消息标题",
        "content": "消息内容",
        "recipient": "user@example.com",
        "status": "sent",
        "channel_type": "email",
        "created_at": "2023-01-01T10:00:00Z",
        "sent_at": "2023-01-01T10:01:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "size": 10,
    "pages": 10
  }
}
```

### 获取消息详情

```http
GET /messages/{message_id}
Authorization: Bearer <token>
```

### 重发消息

```http
POST /messages/{message_id}/resend
Authorization: Bearer <token>
```

### 取消消息

```http
POST /messages/{message_id}/cancel
Authorization: Bearer <token>
```

### 获取发送记录

```http
GET /messages/{message_id}/records
Authorization: Bearer <token>
```

## 渠道管理

### 创建渠道

```http
POST /channels
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "name": "SMTP邮件渠道",
  "type": "email",
  "description": "公司SMTP邮件服务",
  "auth_config": {
    "host": "smtp.company.com",
    "port": 587,
    "username": "noreply@company.com",
    "password": "password123",
    "encryption": "tls"
  },
  "settings": {
    "timeout": 30,
    "max_retries": 3,
    "from_name": "公司通知"
  }
}
```

### 获取渠道列表

```http
GET /channels?type=email&status=active
Authorization: Bearer <token>
```

### 获取渠道详情

```http
GET /channels/{channel_id}
Authorization: Bearer <token>
```

### 更新渠道

```http
PUT /channels/{channel_id}
Authorization: Bearer <token>
```

### 删除渠道

```http
DELETE /channels/{channel_id}
Authorization: Bearer <token>
```

### 测试渠道

```http
POST /channels/{channel_id}/test
Authorization: Bearer <token>
```

### 获取渠道统计

```http
GET /channels/{channel_id}/stats
Authorization: Bearer <token>
```

## 模板管理

### 创建模板

```http
POST /templates
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "name": "欢迎邮件模板",
  "type": "email",
  "subject": "欢迎加入{{.company_name}}",
  "content": "亲爱的{{.name}}，欢迎加入我们！您的账号是：{{.username}}",
  "variables": {
    "company_name": "公司名称",
    "name": "用户姓名",
    "username": "用户名"
  },
  "settings": {
    "content_type": "html"
  }
}
```

### 获取模板列表

```http
GET /templates?type=email&status=active
Authorization: Bearer <token>
```

### 预览模板

```http
POST /templates/preview
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "subject": "欢迎加入{{.company_name}}",
  "content": "亲爱的{{.name}}，欢迎加入我们！",
  "variables": {
    "company_name": "测试公司",
    "name": "张三"
  },
  "is_html": false
}
```

### 克隆模板

```http
POST /templates/{template_id}/clone
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "name": "新模板名称"
}
```

## 用户管理

### 获取用户资料

```http
GET /users/profile
Authorization: Bearer <token>
```

### 更新用户资料

```http
PUT /users/profile
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "full_name": "新姓名",
  "avatar": "http://example.com/avatar.jpg"
}
```

### 修改密码

```http
PUT /users/password
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "old_password": "旧密码",
  "new_password": "新密码"
}
```

### 获取用户列表（管理员）

```http
GET /users?page=1&size=10&username=admin&status=active
Authorization: Bearer <token>
```

### 创建用户（管理员）

```http
POST /users
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "username": "newuser",
  "email": "newuser@example.com",
  "password": "password123",
  "full_name": "新用户"
}
```

## 路由规则管理

### 创建路由规则

```http
POST /routing/rules
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "name": "API消息路由",
  "description": "API来源的消息路由到邮件渠道",
  "priority": 100,
  "conditions": {
    "source": "api",
    "priority": ["high", "medium"]
  },
  "actions": {
    "channel_ids": [1, 2],
    "strategy": "load_balance"
  }
}
```

### 测试路由规则

```http
POST /routing/rules/test
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "message": {
    "source": "api",
    "priority": "high",
    "channel_type": "email"
  }
}
```

## 系统管理

### 获取系统统计

```http
GET /system/stats
Authorization: Bearer <token>
```

**响应**:
```json
{
  "success": true,
  "code": 200,
  "data": {
    "messages": {
      "total": 10000,
      "sent": 9500,
      "failed": 300,
      "pending": 200
    },
    "channels": {
      "total": 5,
      "active": 4,
      "healthy": 3
    },
    "queue": {
      "length": 50,
      "processing": 10,
      "workers": 5
    },
    "system": {
      "uptime": 86400,
      "cpu_usage": 45.2,
      "memory_usage": 68.5
    }
  }
}
```

### 获取系统健康状态

```http
GET /system/health
Authorization: Bearer <token>
```

### 获取队列状态

```http
GET /system/queues
Authorization: Bearer <token>
```

### 获取配置

```http
GET /system/config
Authorization: Bearer <token>
```

### 更新配置

```http
PUT /system/config/{key}
Authorization: Bearer <token>
```

**请求体**:
```json
{
  "value": "新配置值",
  "description": "配置描述"
}
```

## 错误响应

所有错误响应都遵循统一格式：

```json
{
  "success": false,
  "code": 400,
  "message": "错误描述",
  "errors": [
    {
      "field": "字段名",
      "message": "字段错误信息"
    }
  ]
}
```

### 常见错误码

- `400` - 请求参数错误
- `401` - 未认证或令牌无效
- `403` - 权限不足
- `404` - 资源不存在
- `409` - 资源冲突
- `422` - 业务逻辑错误
- `429` - 请求频率限制
- `500` - 服务器内部错误

## 限流

API实施了速率限制：

- **全局限制**: 每秒1000请求
- **用户限制**: 每用户每分钟100请求
- **消息发送**: 每用户每分钟50条消息
- **批量发送**: 每用户每分钟10次批量请求

限流信息通过响应头返回：

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1640995200
```

## WebSocket

系统支持WebSocket实时消息推送：

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws/messages');

ws.onopen = function() {
    // 发送认证信息
    ws.send(JSON.stringify({
        type: 'auth',
        token: 'your-jwt-token'
    }));
};

ws.onmessage = function(event) {
    const data = JSON.parse(event.data);
    console.log('收到消息:', data);
};

// 发送消息
ws.send(JSON.stringify({
    type: 'message',
    data: {
        title: '实时消息',
        content: '这是通过WebSocket发送的消息',
        recipient: 'user@example.com'
    }
}));
```
