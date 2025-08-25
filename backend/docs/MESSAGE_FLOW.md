# 消息处理流程说明

## 正确的消息处理流程

### 1. 消息入队阶段
```
用户请求 → API接口 → 消息验证 → 保存到数据库 → 加入Redis队列
```

### 2. 消息处理阶段
```
Redis队列 → 队列工作者 → 消息处理器 → 渠道管理器 → 具体渠道 → 实际发送
```

### 3. 详细流程图

```mermaid
graph TD
    A[用户发送消息请求] --> B[API接口接收]
    B --> C[消息验证]
    C --> D[保存到数据库]
    D --> E[加入Redis队列]
    
    E --> F[队列工作者获取消息]
    F --> G[消息处理器处理]
    G --> H[选择渠道]
    H --> I{渠道类型}
    
    I -->|邮件| J[邮件渠道]
    I -->|短信| K[短信渠道]
    I -->|Webhook| L[Webhook渠道]
    
    J --> M[SMTP发送邮件]
    K --> N[调用短信API]
    L --> O[发送HTTP请求]
    
    M --> P{发送成功?}
    N --> P
    O --> P
    
    P -->|成功| Q[更新消息状态为成功]
    P -->|失败| R{可以重试?}
    
    R -->|是| S[等待重试延迟]
    S --> H
    R -->|否| T{有备用渠道?}
    
    T -->|是| U[尝试备用渠道]
    U --> H
    T -->|否| V[标记消息失败]
    
    Q --> W[完成处理]
    V --> W
```

## 关键设计原则

### ✅ 正确的做法

1. **直接渠道发送**: 消息处理器直接调用具体渠道发送消息
   ```go
   // 消息处理器 → 渠道管理器 → 具体渠道
   result, err := p.channelManager.SendMessage(ctx, channelID, message, options)
   ```

2. **处理器内重试**: 重试逻辑在消息处理器内部处理
   ```go
   if p.canRetry(message, queueMessage.RetryCount) {
       time.Sleep(p.options.RetryDelay)
       retryResult, retryErr := p.processMessage(processCtx, message)
   }
   ```

3. **状态跟踪**: 每次发送尝试都记录状态和结果
   ```go
   if err := p.createSendRecord(processCtx, message, result, err); err != nil {
       logger.Error("Failed to create send record: %v", err)
   }
   ```

### ❌ 错误的做法

1. **重新入队**: 发送失败时不应该重新加入队列
   ```go
   // 错误：返回错误让队列重新入队
   return err // 这会导致消息重新进入队列
   ```

2. **无限重试**: 没有重试次数限制
   ```go
   // 错误：没有检查重试次数
   for {
       if err := send(); err == nil {
           break
       }
   }
   ```

## 具体渠道实现

### 邮件渠道发送流程
```go
func (c *EmailChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
    // 1. 创建邮件消息
    m := gomail.NewMessage()
    m.SetHeader("From", c.config.From)
    m.SetHeader("To", message.Recipient)
    m.SetHeader("Subject", message.Title)
    m.SetBody("text/html", message.Content)
    
    // 2. 直接发送邮件
    err := c.dialer.DialAndSend(m)
    
    // 3. 返回发送结果
    return &SendResult{
        Success: err == nil,
        Error:   err.Error(),
    }, err
}
```

### 短信渠道发送流程
```go
func (c *SMSChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
    // 1. 构建短信请求
    params := map[string]string{
        "PhoneNumbers": message.Recipient,
        "SignName":     c.config.SignName,
        "TemplateCode": "SMS_123456",
        "TemplateParam": message.Content,
    }
    
    // 2. 调用短信服务商API
    resp, err := c.httpClient.Do(req)
    
    // 3. 返回发送结果
    return &SendResult{
        Success: resp.StatusCode == 200,
        Error:   err.Error(),
    }, err
}
```

### Webhook渠道发送流程
```go
func (c *WebhookChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
    // 1. 构建Webhook负载
    payload := &WebhookPayload{
        MessageID: message.ID,
        Content:   message.Content,
        Recipient: message.Recipient,
    }
    
    // 2. 发送HTTP请求
    resp, err := c.httpClient.Do(req)
    
    // 3. 返回发送结果
    return &SendResult{
        Success: resp.StatusCode >= 200 && resp.StatusCode < 300,
        Error:   err.Error(),
    }, err
}
```

## 重试和故障转移机制

### 重试机制
```go
// 在消息处理器中处理重试
if p.canRetry(message, queueMessage.RetryCount) {
    // 等待重试延迟
    time.Sleep(p.options.RetryDelay)
    
    // 直接重试发送，不重新入队
    retryResult, retryErr := p.processMessage(processCtx, message)
    if retryErr == nil {
        // 重试成功
        return nil
    }
}
```

### 故障转移机制
```go
// 主渠道失败后，尝试备用渠道
if p.options.EnableFallback && p.options.FallbackChannel > 0 {
    if fallbackErr := p.tryFallbackChannel(processCtx, message); fallbackErr == nil {
        // 备用渠道成功
        return nil
    }
}
```

## 监控和统计

### 发送记录
每次发送尝试都会创建发送记录：
```go
record := &model.SendRecord{
    MessageID:       message.ID,
    ChannelID:       result.ChannelID,
    Status:          "success" or "failed",
    ResponseCode:    result.ResponseCode,
    ResponseMessage: result.ResponseMsg,
    AttemptCount:    message.RetryCount + 1,
}
```

### 渠道统计
每个渠道维护统计信息：
```go
type ChannelStats struct {
    TotalSent    int64   `json:"total_sent"`
    SuccessCount int64   `json:"success_count"`
    FailedCount  int64   `json:"failed_count"`
    SuccessRate  float64 `json:"success_rate"`
    AvgLatency   float64 `json:"avg_latency"`
}
```

## 总结

正确的消息处理流程确保了：

1. **高效处理**: 消息不会在队列中反复循环
2. **可靠发送**: 通过重试和故障转移保证消息送达
3. **状态跟踪**: 完整记录每次发送尝试的结果
4. **性能监控**: 实时统计各渠道的发送情况

这样的设计既保证了消息的可靠性，又避免了队列阻塞和资源浪费。
