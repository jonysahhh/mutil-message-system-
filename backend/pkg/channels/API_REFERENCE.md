# 渠道系统 API 参考

## 接口概览

### Channel 接口

所有渠道必须实现的核心接口。

```go
type Channel interface {
    // 基础信息
    GetType() model.ChannelType
    GetName() string
    GetID() uint
    
    // 核心功能
    Send(ctx context.Context, message *model.Message) (*SendResult, error)
    Test(ctx context.Context) error
    IsHealthy(ctx context.Context) bool
    
    // 配置管理
    GetConfig() *model.Channel
    UpdateConfig(config *model.Channel) error
    
    // 统计信息
    GetStats(ctx context.Context) (*ChannelStats, error)
}
```

#### 方法详解

##### GetType()
```go
func GetType() model.ChannelType
```
**功能**: 返回渠道类型
**返回值**: 
- `model.ChannelTypeEmail`: 邮件渠道
- `model.ChannelTypeSMS`: 短信渠道  
- `model.ChannelTypeWebhook`: Webhook渠道

##### GetName()
```go
func GetName() string
```
**功能**: 返回渠道名称
**返回值**: 渠道的友好名称，如"Gmail SMTP"

##### GetID()
```go
func GetID() uint
```
**功能**: 返回渠道唯一标识符
**返回值**: 数据库中的渠道ID

##### Send()
```go
func Send(ctx context.Context, message *model.Message) (*SendResult, error)
```
**功能**: 发送消息
**参数**:
- `ctx`: 上下文，用于超时控制和取消
- `message`: 要发送的消息对象

**返回值**:
- `*SendResult`: 发送结果详情
- `error`: 发送过程中的错误

**SendResult 结构**:
```go
type SendResult struct {
    Success      bool                   `json:"success"`       // 是否成功
    MessageID    int64                  `json:"message_id"`    // 消息ID
    ChannelID    uint                   `json:"channel_id"`    // 渠道ID
    ResponseCode string                 `json:"response_code"` // 响应代码
    ResponseMsg  string                 `json:"response_message"` // 响应消息
    ResponseData map[string]interface{} `json:"response_data"` // 响应数据
    SentAt       time.Time              `json:"sent_at"`       // 发送时间
    Duration     time.Duration          `json:"duration"`      // 处理耗时
    Error        string                 `json:"error,omitempty"` // 错误信息
}
```

##### Test()
```go
func Test(ctx context.Context) error
```
**功能**: 测试渠道连接
**参数**: `ctx` - 上下文
**返回值**: 测试失败时返回错误

##### IsHealthy()
```go
func IsHealthy(ctx context.Context) bool
```
**功能**: 检查渠道健康状态
**参数**: `ctx` - 上下文
**返回值**: 健康状态布尔值

##### GetConfig()
```go
func GetConfig() *model.Channel
```
**功能**: 获取渠道配置
**返回值**: 完整的渠道配置对象

##### UpdateConfig()
```go
func UpdateConfig(config *model.Channel) error
```
**功能**: 更新渠道配置
**参数**: `config` - 新的配置对象
**返回值**: 更新失败时返回错误

##### GetStats()
```go
func GetStats(ctx context.Context) (*ChannelStats, error)
```
**功能**: 获取渠道统计信息
**返回值**: 统计信息对象和可能的错误

**ChannelStats 结构**:
```go
type ChannelStats struct {
    ChannelID    uint      `json:"channel_id"`     // 渠道ID
    ChannelName  string    `json:"channel_name"`   // 渠道名称
    ChannelType  string    `json:"channel_type"`   // 渠道类型
    TotalSent    int64     `json:"total_sent"`     // 总发送数
    SuccessCount int64     `json:"success_count"`  // 成功数
    FailedCount  int64     `json:"failed_count"`   // 失败数
    SuccessRate  float64   `json:"success_rate"`   // 成功率
    AvgLatency   float64   `json:"avg_latency"`    // 平均延迟(ms)
    LastSentAt   time.Time `json:"last_sent_at"`   // 最后发送时间
    LastError    string    `json:"last_error,omitempty"` // 最后错误
    LastErrorAt  time.Time `json:"last_error_at,omitempty"` // 最后错误时间
}
```

### ChannelManager 接口

渠道管理器接口，负责渠道的注册、管理和消息发送。

```go
type ChannelManager interface {
    // 渠道管理
    RegisterChannel(channel Channel) error
    UnregisterChannel(channelID uint) error
    GetChannel(channelID uint) (Channel, error)
    GetChannelsByType(channelType model.ChannelType) []Channel
    GetAllChannels() []Channel
    
    // 消息发送
    SendMessage(ctx context.Context, channelID uint, message *model.Message, options *SendOptions) (*SendResult, error)
    
    // 渠道选择
    SelectBestChannel(ctx context.Context, channelType model.ChannelType) (Channel, error)
    GetAvailableChannels(ctx context.Context, channelType model.ChannelType) []Channel
    
    // 监控和统计
    TestChannel(ctx context.Context, channelID uint) error
    GetChannelStats(ctx context.Context, channelID uint) (*ChannelStats, error)
    GetAllChannelStats(ctx context.Context) (map[uint]*ChannelStats, error)
    
    // 配置管理
    LoadChannelsFromConfig(configs []*model.Channel) error
}
```

#### 方法详解

##### RegisterChannel()
```go
func RegisterChannel(channel Channel) error
```
**功能**: 注册新渠道到管理器
**参数**: `channel` - 要注册的渠道实例
**返回值**: 注册失败时返回错误
**错误情况**:
- 渠道为nil
- 渠道ID为0
- 渠道ID已存在

##### SendMessage()
```go
func SendMessage(ctx context.Context, channelID uint, message *model.Message, options *SendOptions) (*SendResult, error)
```
**功能**: 通过指定渠道发送消息
**参数**:
- `ctx`: 上下文
- `channelID`: 目标渠道ID
- `message`: 消息对象
- `options`: 发送选项

**SendOptions 结构**:
```go
type SendOptions struct {
    Timeout  time.Duration          `json:"timeout"`  // 超时时间
    Retries  int                    `json:"retries"`  // 重试次数
    Headers  map[string]string      `json:"headers"`  // 自定义头部
    Metadata map[string]interface{} `json:"metadata"` // 元数据
    Priority model.Priority         `json:"priority"` // 优先级
    Async    bool                   `json:"async"`    // 是否异步
}
```

##### SelectBestChannel()
```go
func SelectBestChannel(ctx context.Context, channelType model.ChannelType) (Channel, error)
```
**功能**: 根据类型选择最佳渠道
**选择策略**: 基于成功率和健康状态
**返回值**: 最佳渠道实例或错误

### ChannelFactory 接口

渠道工厂接口，负责创建和验证渠道实例。

```go
type ChannelFactory interface {
    CreateChannel(config *model.Channel) (Channel, error)
    GetSupportedTypes() []model.ChannelType
    ValidateConfig(channelType model.ChannelType, config map[string]interface{}) error
    GetConfigTemplates() []ChannelConfigTemplate
}
```

#### 方法详解

##### CreateChannel()
```go
func CreateChannel(config *model.Channel) (Channel, error)
```
**功能**: 根据配置创建渠道实例
**参数**: `config` - 渠道配置对象
**返回值**: 渠道实例或错误

##### ValidateConfig()
```go
func ValidateConfig(channelType model.ChannelType, config map[string]interface{}) error
```
**功能**: 验证渠道配置
**参数**:
- `channelType`: 渠道类型
- `config`: 配置映射

**验证规则**:
- 必需字段检查
- 数据类型验证
- 取值范围验证
- 格式验证

### MessageProcessor 接口

消息处理器，负责处理队列中的消息。

```go
type MessageProcessor struct {
    channelManager ChannelManager
    messageRepo    MessageRepository
    options        *ProcessorOptions
}
```

#### 核心方法

##### HandleMessage()
```go
func HandleMessage(ctx context.Context, queueMessage *queue.QueueMessage) error
```
**功能**: 处理队列消息
**处理流程**:
1. 更新消息状态为处理中
2. 选择合适的渠道
3. 执行消息发送
4. 处理发送结果（成功/重试/失败）
5. 创建发送记录

**ProcessorOptions 配置**:
```go
type ProcessorOptions struct {
    MaxRetries      int           `json:"max_retries"`      // 最大重试次数
    RetryDelay      time.Duration `json:"retry_delay"`      // 重试延迟
    ProcessTimeout  time.Duration `json:"process_timeout"`  // 处理超时
    EnableFallback  bool          `json:"enable_fallback"`  // 启用故障转移
    FallbackChannel uint          `json:"fallback_channel"` // 备用渠道ID
}
```

## 错误处理

### 错误类型

#### ChannelError
```go
type ChannelError struct {
    ChannelID   uint   `json:"channel_id"`   // 渠道ID
    ChannelName string `json:"channel_name"` // 渠道名称
    Code        string `json:"code"`         // 错误代码
    Message     string `json:"message"`      // 错误消息
    Temporary   bool   `json:"temporary"`    // 是否临时错误
}
```

#### 错误代码

**通用错误**:
- `CHANNEL_NOT_FOUND`: 渠道不存在
- `CHANNEL_DISABLED`: 渠道已禁用
- `CHANNEL_UNHEALTHY`: 渠道不健康
- `CONFIG_INVALID`: 配置无效
- `TIMEOUT`: 操作超时

**邮件错误**:
- `SMTP_AUTH_FAILED`: SMTP认证失败
- `SMTP_CONNECTION_FAILED`: SMTP连接失败
- `INVALID_EMAIL_FORMAT`: 邮箱格式错误

**短信错误**:
- `SMS_SIGNATURE_FAILED`: 短信签名验证失败
- `SMS_QUOTA_EXCEEDED`: 短信配额超限
- `INVALID_PHONE_NUMBER`: 手机号格式错误

**Webhook错误**:
- `WEBHOOK_TIMEOUT`: Webhook超时
- `WEBHOOK_AUTH_FAILED`: Webhook认证失败
- `INVALID_WEBHOOK_URL`: Webhook URL无效

### 错误处理策略

#### 临时错误
- 自动重试
- 指数退避
- 故障转移

#### 永久错误
- 立即失败
- 记录错误日志
- 通知管理员

## 使用示例

### 基本使用

```go
// 创建管理器
factory := channels.NewDefaultChannelFactory()
manager := channels.NewDefaultChannelManager(factory)

// 注册渠道
emailChannel, _ := factory.CreateChannel(emailConfig)
manager.RegisterChannel(emailChannel)

// 发送消息
result, err := manager.SendMessage(ctx, channelID, message, options)
if err != nil {
    log.Printf("Send failed: %v", err)
} else {
    log.Printf("Send success: %+v", result)
}
```

### 高级使用

```go
// 选择最佳渠道
channel, err := manager.SelectBestChannel(ctx, model.ChannelTypeEmail)
if err != nil {
    return err
}

// 自定义发送选项
options := &channels.SendOptions{
    Timeout:  time.Second * 30,
    Priority: model.PriorityHigh,
    Headers: map[string]string{
        "X-Request-ID": requestID,
    },
    Metadata: map[string]interface{}{
        "source": "api",
        "user_id": userID,
    },
}

// 发送消息
result, err := manager.SendMessage(ctx, channel.GetID(), message, options)
```

### 监控和统计

```go
// 获取所有渠道统计
stats, err := manager.GetAllChannelStats(ctx)
for channelID, stat := range stats {
    log.Printf("Channel %d: Success Rate %.2f%%", 
        channelID, stat.SuccessRate)
}

// 健康检查
health := manager.HealthCheck(ctx)
for channelID, healthy := range health {
    if !healthy {
        log.Printf("Channel %d is unhealthy", channelID)
    }
}
```

## 配置参考

### 默认配置

```go
// 默认发送选项
func DefaultSendOptions() *SendOptions {
    return &SendOptions{
        Timeout:  time.Second * 30,
        Retries:  0,
        Headers:  make(map[string]string),
        Metadata: make(map[string]interface{}),
        Priority: model.PriorityMedium,
        Async:    false,
    }
}

// 默认处理器选项
func DefaultProcessorOptions() *ProcessorOptions {
    return &ProcessorOptions{
        MaxRetries:     3,
        RetryDelay:     time.Second * 5,
        ProcessTimeout: time.Minute * 5,
        EnableFallback: false,
    }
}
```

### 性能调优

```go
// HTTP客户端优化
httpClient := &http.Client{
    Timeout: time.Second * 30,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// 渠道并发控制
channelConfig.MaxConcurrency = 10
channelConfig.Timeout = 30
```

通过这个API参考文档，开发者可以快速了解和使用渠道系统的各个接口和功能。
