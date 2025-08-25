# Worker工作者绑定消费函数指南

本指南详细介绍如何在消息队列系统中为worker工作者绑定自定义的消费函数。

## 🎯 **绑定方式概览**

系统提供了两种主要的消费函数绑定方式：

1. **接口方式**: 实现`MessageHandler`接口
2. **函数方式**: 使用`MessageHandlerFunc`函数类型

## 🔧 **方法1: 接口方式绑定**

### 1.1 实现MessageHandler接口

```go
// MessageHandler 消息处理器接口
type MessageHandler interface {
    HandleMessage(ctx context.Context, message *QueueMessage) error
}
```

### 1.2 创建自定义处理器

```go
// 邮件处理器
type EmailHandler struct {
    emailService *EmailService
    config       *EmailConfig
}

func (h *EmailHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    // 处理邮件发送逻辑
    err := h.emailService.SendEmail(ctx, &EmailRequest{
        To:      msg.Recipient,
        Subject: msg.Title,
        Body:    msg.Content,
    })
    
    if err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }
    
    return nil
}

// SMS处理器
type SMSHandler struct {
    smsService *SMSService
}

func (h *SMSHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    err := h.smsService.SendSMS(ctx, &SMSRequest{
        Phone:   msg.Recipient,
        Content: msg.Content,
    })
    
    return err
}
```

### 1.3 注册处理器

```go
// 创建队列管理器
manager := queue.NewManager(redisClient, config)

// 单个注册
emailHandler := &EmailHandler{emailService: emailSvc}
manager.RegisterHandler("urgent_priority", emailHandler)

smsHandler := &SMSHandler{smsService: smsSvc}
manager.RegisterHandler("high_priority", smsHandler)

// 批量注册
handlers := map[string]queue.MessageHandler{
    "medium_priority": &PushHandler{pushService: pushSvc},
    "low_priority":    &WebhookHandler{webhookService: webhookSvc},
}
manager.RegisterHandlers(handlers)
```

## 🚀 **方法2: 函数方式绑定**

### 2.1 使用MessageHandlerFunc

```go
// MessageHandlerFunc 函数式处理器类型
type MessageHandlerFunc func(ctx context.Context, message *QueueMessage) error
```

### 2.2 创建处理函数

```go
// 邮件处理函数
func handleEmailMessage(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    fmt.Printf("Processing email: %s\n", msg.Title)
    
    // 邮件发送逻辑
    time.Sleep(100 * time.Millisecond) // 模拟处理时间
    
    return nil
}

// 短信处理函数
func handleSMSMessage(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    fmt.Printf("Processing SMS: %s\n", msg.Title)
    
    // SMS发送逻辑
    time.Sleep(50 * time.Millisecond)
    
    return nil
}
```

### 2.3 注册处理函数

```go
// 单个函数注册
manager.RegisterHandlerFunc("urgent_priority", handleEmailMessage)
manager.RegisterHandlerFunc("high_priority", handleSMSMessage)

// 内联函数注册
manager.RegisterHandlerFunc("medium_priority", func(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    fmt.Printf("Processing push notification: %s\n", msg.Title)
    // 处理逻辑...
    return nil
})

// 批量函数注册
handlerFuncs := map[string]queue.MessageHandlerFunc{
    "low_priority": func(ctx context.Context, message *queue.QueueMessage) error {
        msg := message.Message
        fmt.Printf("Processing webhook: %s\n", msg.Title)
        // 处理逻辑...
        return nil
    },
    "retry_queue": func(ctx context.Context, message *queue.QueueMessage) error {
        msg := message.Message
        fmt.Printf("Retrying message: %s\n", msg.Title)
        // 重试逻辑...
        return nil
    },
}
manager.RegisterHandlerFuncs(handlerFuncs)
```

## 📋 **完整使用示例**

### 基本使用流程

```go
package main

import (
    "context"
    "multi-message-system/pkg/queue"
    "github.com/redis/go-redis/v9"
)

func main() {
    // 1. 创建Redis客户端
    redisClient := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    // 2. 创建队列管理器
    manager := queue.NewManager(redisClient, config)

    // 3. 注册消费函数
    manager.RegisterHandlerFunc("urgent_priority", func(ctx context.Context, message *queue.QueueMessage) error {
        // 紧急消息处理逻辑
        fmt.Printf("Processing urgent message: %s\n", message.Message.Title)
        return nil
    })

    manager.RegisterHandlerFunc("high_priority", func(ctx context.Context, message *queue.QueueMessage) error {
        // 高优先级消息处理逻辑
        fmt.Printf("Processing high priority message: %s\n", message.Message.Title)
        return nil
    })

    // 4. 启动管理器
    ctx := context.Background()
    manager.Start(ctx)

    // 5. 发送消息
    message := &model.Message{
        ID:       snowflake.GenerateID(),
        Title:    "Test Message",
        Content:  "Hello World",
        Priority: model.PriorityUrgent,
    }
    manager.EnqueueMessageWithPriority(ctx, message)

    // 6. 等待处理完成
    time.Sleep(5 * time.Second)

    // 7. 停止管理器
    manager.Stop(ctx)
}
```

## 🎛️ **高级特性**

### 错误处理和重试

```go
manager.RegisterHandlerFunc("high_priority", func(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    // 处理逻辑
    err := processMessage(msg)
    if err != nil {
        // 返回错误会触发重试机制
        return fmt.Errorf("processing failed: %w", err)
    }
    
    return nil // 返回nil表示处理成功
})
```

### 上下文处理

```go
manager.RegisterHandlerFunc("medium_priority", func(ctx context.Context, message *queue.QueueMessage) error {
    // 检查上下文取消
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }
    
    // 使用上下文进行超时控制
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    
    return processWithTimeout(ctx, message.Message)
})
```

### 消息类型路由

```go
manager.RegisterHandlerFunc("message_processing", func(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    // 根据渠道类型路由到不同处理逻辑
    switch msg.ChannelType {
    case model.ChannelTypeEmail:
        return handleEmail(ctx, msg)
    case model.ChannelTypeSMS:
        return handleSMS(ctx, msg)
    case model.ChannelTypePush:
        return handlePush(ctx, msg)
    case model.ChannelTypeWebhook:
        return handleWebhook(ctx, msg)
    default:
        return fmt.Errorf("unsupported channel type: %s", msg.ChannelType)
    }
})
```

## 📊 **监控和调试**

### 处理统计

```go
manager.RegisterHandlerFunc("urgent_priority", func(ctx context.Context, message *queue.QueueMessage) error {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        fmt.Printf("Message processed in %v\n", duration)
    }()
    
    // 处理逻辑
    return processMessage(message.Message)
})
```

### 日志记录

```go
manager.RegisterHandlerFunc("high_priority", func(ctx context.Context, message *queue.QueueMessage) error {
    msg := message.Message
    
    logger.Info("Starting to process message: ID=%d, Title=%s", msg.ID, msg.Title)
    
    err := processMessage(msg)
    if err != nil {
        logger.Error("Failed to process message: ID=%d, Error=%v", msg.ID, err)
        return err
    }
    
    logger.Info("Successfully processed message: ID=%d", msg.ID)
    return nil
})
```

## ⚠️ **最佳实践**

### 1. 错误处理
- 返回错误会触发重试机制
- 使用有意义的错误消息
- 区分可重试和不可重试的错误

### 2. 性能优化
- 避免在处理函数中进行长时间阻塞操作
- 使用上下文进行超时控制
- 合理设置处理时间

### 3. 资源管理
- 正确关闭资源连接
- 使用连接池管理数据库连接
- 避免内存泄漏

### 4. 监控和日志
- 记录关键处理步骤
- 监控处理时间和成功率
- 设置合适的日志级别

## 🔧 **故障排除**

### 常见问题

1. **处理器未注册**: 确保在启动管理器前注册处理器
2. **处理函数panic**: 在函数中添加recover机制
3. **处理超时**: 检查处理逻辑的执行时间
4. **重试循环**: 检查错误处理逻辑，避免永久失败的消息

### 调试技巧

```go
// 添加调试信息
manager.RegisterHandlerFunc("debug_queue", func(ctx context.Context, message *queue.QueueMessage) error {
    fmt.Printf("Debug: Processing message %d\n", message.Message.ID)
    fmt.Printf("Debug: Message content: %s\n", message.Message.Content)
    fmt.Printf("Debug: Retry count: %d\n", message.RetryCount)
    
    // 处理逻辑...
    
    return nil
})
```

通过以上方式，你可以灵活地为不同的队列绑定不同的消费函数，实现个性化的消息处理逻辑。
