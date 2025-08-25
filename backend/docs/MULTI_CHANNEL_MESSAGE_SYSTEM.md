# 多渠道消息转发系统

## 概述

多渠道消息转发系统是一个高性能、可扩展的消息发送平台，支持多种消息渠道（邮件、短信、Webhook等），具备优先级队列、重试机制、故障转移等企业级功能。

## 核心特性

### 🚀 多渠道支持
- **邮件渠道**: 支持SMTP协议，兼容Gmail、Outlook等主流邮件服务
- **短信渠道**: 支持阿里云、腾讯云等主流短信服务商
- **Webhook渠道**: 支持HTTP/HTTPS webhook调用
- **可扩展**: 易于添加新的消息渠道类型

### 📊 优先级队列
- 支持4个优先级：紧急(urgent)、高(high)、中(medium)、低(low)
- 基于Redis的高性能队列实现
- 支持定时消息发送

### 🔄 可靠性保障
- 自动重试机制，可配置重试次数和延迟
- 故障转移支持，主渠道失败时自动切换备用渠道
- 消息状态跟踪和发送记录

### 📈 监控与统计
- 实时渠道健康状态监控
- 详细的发送统计信息
- 性能指标收集

## 系统架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   消息API接口    │    │   消息队列管理   │    │   渠道管理器     │
│                │    │                │    │                │
│ - 消息接收      │───▶│ - 优先级队列    │───▶│ - 渠道选择      │
│ - 参数验证      │    │ - 定时调度      │    │ - 负载均衡      │
│ - 消息入队      │    │ - 工作者管理    │    │ - 健康检查      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       │
                       ┌─────────────────┐            │
                       │   消息处理器     │◀───────────┘
                       │                │
                       │ - 消息处理      │
                       │ - 重试逻辑      │
                       │ - 状态更新      │
                       └─────────────────┘
                                │
                ┌───────────────┼───────────────┐
                │               │               │
        ┌───────▼──────┐ ┌──────▼──────┐ ┌─────▼──────┐
        │   邮件渠道    │ │   短信渠道   │ │ Webhook渠道 │
        │              │ │             │ │            │
        │ - SMTP发送   │ │ - API调用   │ │ - HTTP请求  │
        │ - 认证管理   │ │ - 签名验证  │ │ - 签名验证  │
        └──────────────┘ └─────────────┘ └────────────┘
```

## 快速开始

### 1. 环境准备

确保已安装以下依赖：
- Go 1.19+
- PostgreSQL 12+
- Redis 6+

### 2. 数据库初始化

```sql
-- 运行数据库迁移
go run cmd/migrate/main.go
```

### 3. 配置渠道

```go
// 创建邮件渠道
emailChannel := &model.Channel{
    Type:        model.ChannelTypeEmail,
    Name:        "Gmail SMTP",
    Description: "Gmail SMTP email channel",
    AuthConfig: map[string]interface{}{
        "host":     "smtp.gmail.com",
        "port":     587,
        "username": "your-email@gmail.com",
        "password": "your-app-password",
        "from":     "your-email@gmail.com",
        "use_tls":  true,
    },
    Enabled: true,
}
```

### 4. 启动服务

```go
// 创建消息发送服务
messageSender, err := service.NewMessageSenderService(
    db,
    redisClient,
    messageRepo,
    channelRepo,
    senderConfig,
)

// 启动服务
err = messageSender.Start(ctx)
```

### 5. 发送消息

```go
// 异步发送
message := &model.Message{
    Title:       "Welcome",
    Content:     "Welcome to our service!",
    Recipient:   "user@example.com",
    ChannelType: model.ChannelTypeEmail,
    Priority:    model.PriorityMedium,
}

err := messageSender.SendMessage(ctx, message)

// 同步发送
result, err := messageSender.SendMessageSync(ctx, message)
```

## 渠道配置

### 邮件渠道配置

```json
{
  "host": "smtp.gmail.com",
  "port": 587,
  "username": "your-email@gmail.com",
  "password": "your-app-password",
  "from": "your-email@gmail.com",
  "use_tls": true,
  "use_ssl": false
}
```

### 短信渠道配置

```json
{
  "provider": "aliyun",
  "access_key": "your-access-key",
  "secret_key": "your-secret-key",
  "region": "cn-hangzhou",
  "sign_name": "Your Company"
}
```

### Webhook渠道配置

```json
{
  "url": "https://api.example.com/webhook",
  "method": "POST",
  "content_type": "application/json",
  "timeout": 30,
  "max_retries": 3,
  "headers": {
    "Authorization": "Bearer your-token"
  }
}
```

## API使用示例

### 发送邮件

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Welcome Email",
    "content": "Welcome to our service!",
    "content_type": "html",
    "recipient": "user@example.com",
    "channel_type": "email",
    "priority": "medium"
  }'
```

### 发送短信

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Your verification code: 123456",
    "recipient": "+1234567890",
    "channel_type": "sms",
    "priority": "high"
  }'
```

### 发送Webhook

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "content": "{\"event\": \"order_completed\", \"order_id\": \"12345\"}",
    "content_type": "json",
    "recipient": "https://api.example.com/webhook",
    "channel_type": "webhook",
    "priority": "medium"
  }'
```

## 监控与运维

### 获取系统统计

```bash
curl http://localhost:8080/api/v1/stats
```

### 获取渠道状态

```bash
curl http://localhost:8080/api/v1/channels/stats
```

### 获取队列状态

```bash
curl http://localhost:8080/api/v1/queues/stats
```

## 配置参数

### 消息发送服务配置

```go
type MessageSenderConfig struct {
    WorkerCount     int           // 工作者数量
    QueueName       string        // 队列名称
    MaxRetries      int           // 最大重试次数
    RetryDelay      time.Duration // 重试延迟
    ProcessTimeout  time.Duration // 处理超时
    EnableFallback  bool          // 启用故障转移
    FallbackChannel uint          // 备用渠道ID
}
```

### 队列配置

```go
type QueueConfig struct {
    MaxLength         int           // 队列最大长度
    MaxRetries        int           // 最大重试次数
    VisibilityTimeout time.Duration // 可见性超时
    RetryDelay        time.Duration // 重试延迟
    WorkerCount       int           // 工作者数量
}
```

## 最佳实践

1. **渠道配置**: 为不同类型的消息配置专用渠道
2. **优先级设置**: 合理设置消息优先级，避免低优先级消息阻塞
3. **重试策略**: 根据渠道特性配置合适的重试次数和延迟
4. **监控告警**: 设置渠道健康状态监控和告警
5. **容量规划**: 根据消息量合理配置工作者数量和队列长度

## 故障排除

### 常见问题

1. **消息发送失败**: 检查渠道配置和网络连接
2. **队列堆积**: 增加工作者数量或检查处理逻辑
3. **渠道不健康**: 检查认证信息和服务可用性

### 日志分析

系统提供详细的日志记录，包括：
- 消息入队和出队日志
- 渠道发送结果日志
- 错误和重试日志
- 性能统计日志

## 扩展开发

### 添加新渠道

1. 实现`Channel`接口
2. 在`ChannelFactory`中注册新渠道类型
3. 添加配置验证逻辑
4. 编写单元测试

### 自定义处理逻辑

可以通过实现`MessageHandler`接口来自定义消息处理逻辑：

```go
type CustomHandler struct{}

func (h *CustomHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    // 自定义处理逻辑
    return nil
}
```

## 性能优化

1. **连接池**: 使用连接池减少连接开销
2. **批量处理**: 支持批量消息发送
3. **缓存**: 缓存渠道配置和统计信息
4. **异步处理**: 使用异步模式提高吞吐量

## 安全考虑

1. **认证信息**: 安全存储渠道认证信息
2. **传输加密**: 使用TLS/SSL加密传输
3. **签名验证**: 对Webhook请求进行签名验证
4. **访问控制**: 实施适当的访问控制策略
