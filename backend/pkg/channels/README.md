# 渠道实现详细说明

## 概述

`backend/pkg/channels/` 目录包含了多渠道消息系统的核心渠道实现，提供了统一的接口和多种具体的渠道实现，支持邮件、短信、Webhook等多种消息发送方式。

## 目录结构

```
backend/pkg/channels/
├── interface.go     # 核心接口定义
├── manager.go       # 渠道管理器实现
├── factory.go       # 渠道工厂实现
├── processor.go     # 消息处理器实现
├── email.go         # 邮件渠道实现
├── sms.go          # 短信渠道实现
├── webhook.go      # Webhook渠道实现
└── README.md       # 本文档
```

## 核心架构

```mermaid
graph TB
    %% 消息入口层
    API[API接口层]
    MsgService[消息发送服务<br/>MessageSenderService]
    
    %% 队列层
    Queue[消息队列<br/>Redis Queue]
    QueueManager[队列管理器<br/>Queue Manager]
    
    %% 处理层
    Processor[消息处理器<br/>MessageProcessor]
    
    %% 管理层
    ChannelManager[渠道管理器<br/>ChannelManager]
    ChannelFactory[渠道工厂<br/>ChannelFactory]
    
    %% 渠道层
    EmailChannel[邮件渠道<br/>EmailChannel]
    SMSChannel[短信渠道<br/>SMSChannel]
    WebhookChannel[Webhook渠道<br/>WebhookChannel]
    
    %% 外部服务
    SMTP[SMTP服务器<br/>Gmail/Outlook]
    SMSProvider[短信服务商<br/>阿里云/腾讯云]
    WebhookEndpoint[Webhook端点<br/>HTTP/HTTPS]
    
    %% 数据存储
    DB[(数据库<br/>PostgreSQL)]
    Redis[(Redis<br/>缓存&队列)]
    
    %% 仓库层
    MessageRepo[消息仓库<br/>MessageRepository]
    ChannelRepo[渠道仓库<br/>ChannelRepository]
    
    %% 流程关系
    API --> MsgService
    MsgService --> Queue
    MsgService --> ChannelManager
    
    Queue --> QueueManager
    QueueManager --> Processor
    
    Processor --> ChannelManager
    ChannelManager --> ChannelFactory
    ChannelManager --> EmailChannel
    ChannelManager --> SMSChannel
    ChannelManager --> WebhookChannel
    
    %% 渠道到外部服务
    EmailChannel --> SMTP
    SMSChannel --> SMSProvider
    WebhookChannel --> WebhookEndpoint
    
    %% 数据访问
    MsgService --> MessageRepo
    MsgService --> ChannelRepo
    Processor --> MessageRepo
    
    MessageRepo --> DB
    ChannelRepo --> DB
    Queue --> Redis
    
    %% 样式定义
    classDef apiLayer fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    classDef serviceLayer fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
    classDef queueLayer fill:#fff3e0,stroke:#e65100,stroke-width:2px
    classDef processingLayer fill:#e8f5e8,stroke:#1b5e20,stroke-width:2px
    classDef channelLayer fill:#fff8e1,stroke:#f57f17,stroke-width:2px
    classDef externalLayer fill:#fce4ec,stroke:#880e4f,stroke-width:2px
    classDef dataLayer fill:#e0f2f1,stroke:#004d40,stroke-width:2px
    
    class API apiLayer
    class MsgService serviceLayer
    class Queue,QueueManager queueLayer
    class Processor processingLayer
    class ChannelManager,ChannelFactory,EmailChannel,SMSChannel,WebhookChannel channelLayer
    class SMTP,SMSProvider,WebhookEndpoint externalLayer
    class DB,Redis,MessageRepo,ChannelRepo dataLayer
```

### 消息处理详细流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant API as API接口
    participant MsgService as 消息发送服务
    participant Queue as 消息队列
    participant Processor as 消息处理器
    participant ChannelMgr as 渠道管理器
    participant Channel as 具体渠道
    participant External as 外部服务
    participant DB as 数据库

    %% 消息发送流程
    Client->>API: 发送消息请求
    API->>MsgService: 调用发送服务

    %% 消息验证和保存
    MsgService->>MsgService: 验证消息格式
    MsgService->>DB: 保存消息到数据库
    MsgService->>Queue: 消息入队

    %% 异步处理
    Queue->>Processor: 工作者获取消息
    Processor->>DB: 更新状态为处理中

    %% 渠道选择和发送
    Processor->>ChannelMgr: 选择合适渠道
    ChannelMgr->>ChannelMgr: 负载均衡选择
    ChannelMgr->>Channel: 调用渠道发送
    Channel->>External: 实际发送消息

    %% 处理结果
    External-->>Channel: 返回发送结果
    Channel-->>ChannelMgr: 返回SendResult
    ChannelMgr-->>Processor: 返回处理结果

    %% 成功流程
    alt 发送成功
        Processor->>DB: 更新状态为成功
        Processor->>DB: 创建发送记录
    else 发送失败且可重试
        Processor->>Processor: 等待重试延迟
        Processor->>ChannelMgr: 重试发送
        ChannelMgr->>Channel: 再次调用渠道
        Channel->>External: 重试发送
    else 重试失败且有备用渠道
        Processor->>ChannelMgr: 尝试备用渠道
        ChannelMgr->>Channel: 调用备用渠道
        Channel->>External: 通过备用渠道发送
    else 最终失败
        Processor->>DB: 更新状态为失败
        Processor->>DB: 记录失败原因
    end

    %% 返回结果
    API-->>Client: 返回处理结果
```

### 渠道管理器内部架构

```mermaid
graph TB
    subgraph "渠道管理器 (ChannelManager)"
        direction TB

        subgraph "核心功能模块"
            Registry[渠道注册表<br/>channels map[uint]Channel]
            LoadBalancer[负载均衡器<br/>SelectBestChannel]
            HealthChecker[健康检查器<br/>HealthCheck]
            StatsCollector[统计收集器<br/>GetStats]
        end

        subgraph "管理接口"
            RegisterAPI[RegisterChannel]
            UnregisterAPI[UnregisterChannel]
            GetChannelAPI[GetChannel]
            SendMessageAPI[SendMessage]
        end

        subgraph "选择策略"
            ByType[按类型选择<br/>GetChannelsByType]
            ByHealth[按健康状态<br/>GetAvailableChannels]
            BestChannel[最佳渠道<br/>基于成功率]
        end
    end

    subgraph "渠道工厂 (ChannelFactory)"
        CreateChannel[CreateChannel]
        ValidateConfig[ValidateConfig]
        GetTemplates[GetConfigTemplates]
        SupportedTypes[GetSupportedTypes]
    end

    subgraph "具体渠道实现"
        subgraph "邮件渠道"
            EmailImpl[EmailChannel]
            SMTPDialer[SMTP Dialer]
            EmailConfig[Email Config]
        end

        subgraph "短信渠道"
            SMSImpl[SMSChannel]
            HTTPClient[HTTP Client]
            SMSProviders[多服务商支持<br/>阿里云/腾讯云/华为云]
        end

        subgraph "Webhook渠道"
            WebhookImpl[WebhookChannel]
            HTTPSender[HTTP Sender]
            SignatureGen[签名生成器]
        end
    end

    subgraph "外部依赖"
        ConfigLoader[配置加载器<br/>LoadChannelsFromConfig]
        Mutex[读写锁<br/>sync.RWMutex]
        Logger[日志记录器]
    end

    %% 连接关系
    RegisterAPI --> Registry
    SendMessageAPI --> LoadBalancer
    LoadBalancer --> ByHealth
    LoadBalancer --> BestChannel
    HealthChecker --> Registry
    StatsCollector --> Registry

    Registry --> EmailImpl
    Registry --> SMSImpl
    Registry --> WebhookImpl

    CreateChannel --> EmailImpl
    CreateChannel --> SMSImpl
    CreateChannel --> WebhookImpl

    EmailImpl --> SMTPDialer
    SMSImpl --> HTTPClient
    SMSImpl --> SMSProviders
    WebhookImpl --> HTTPSender
    WebhookImpl --> SignatureGen

    ConfigLoader --> CreateChannel
    Mutex --> Registry

    %% 样式
    classDef coreModule fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef apiModule fill:#f3e5f5,stroke:#7b1fa2,stroke-width:2px
    classDef strategyModule fill:#e8f5e8,stroke:#388e3c,stroke-width:2px
    classDef factoryModule fill:#fff3e0,stroke:#f57c00,stroke-width:2px
    classDef channelModule fill:#fce4ec,stroke:#c2185b,stroke-width:2px
    classDef externalModule fill:#f1f8e9,stroke:#689f38,stroke-width:2px

    class Registry,LoadBalancer,HealthChecker,StatsCollector coreModule
    class RegisterAPI,UnregisterAPI,GetChannelAPI,SendMessageAPI apiModule
    class ByType,ByHealth,BestChannel strategyModule
    class CreateChannel,ValidateConfig,GetTemplates,SupportedTypes factoryModule
    class EmailImpl,SMSImpl,WebhookImpl,SMTPDialer,HTTPClient,SMSProviders,HTTPSender,SignatureGen channelModule
    class ConfigLoader,Mutex,Logger externalModule
```

## 组件详解

### 1. 接口层 (`interface.go`)

定义了整个渠道系统的核心接口和数据结构：

#### 主要接口

- **`Channel`**: 渠道接口，定义了所有渠道必须实现的方法
- **`ChannelManager`**: 渠道管理器接口，负责渠道的注册、管理和消息发送
- **`ChannelFactory`**: 渠道工厂接口，负责创建不同类型的渠道实例
- **`MessageRepository`**: 消息仓库接口，用于消息状态更新和记录创建

#### 核心数据结构

```go
// 发送结果
type SendResult struct {
    Success      bool                   `json:"success"`
    MessageID    int64                  `json:"message_id"`
    ChannelID    uint                   `json:"channel_id"`
    ResponseCode string                 `json:"response_code"`
    ResponseMsg  string                 `json:"response_message"`
    ResponseData map[string]interface{} `json:"response_data"`
    SentAt       time.Time              `json:"sent_at"`
    Duration     time.Duration          `json:"duration"`
    Error        string                 `json:"error,omitempty"`
}

// 渠道统计信息
type ChannelStats struct {
    ChannelID    uint      `json:"channel_id"`
    ChannelName  string    `json:"channel_name"`
    ChannelType  string    `json:"channel_type"`
    TotalSent    int64     `json:"total_sent"`
    SuccessCount int64     `json:"success_count"`
    FailedCount  int64     `json:"failed_count"`
    SuccessRate  float64   `json:"success_rate"`
    AvgLatency   float64   `json:"avg_latency"`
    LastSentAt   time.Time `json:"last_sent_at"`
    LastError    string    `json:"last_error,omitempty"`
    LastErrorAt  time.Time `json:"last_error_at,omitempty"`
}

// 发送选项
type SendOptions struct {
    Timeout  time.Duration          `json:"timeout"`
    Retries  int                    `json:"retries"`
    Headers  map[string]string      `json:"headers"`
    Metadata map[string]interface{} `json:"metadata"`
    Priority model.Priority         `json:"priority"`
    Async    bool                   `json:"async"`
}
```

#### 基础渠道实现

提供了`BaseChannel`结构体，包含所有渠道的通用功能：
- 配置管理
- 统计信息维护
- 基础方法实现

### 2. 渠道管理器 (`manager.go`)

`DefaultChannelManager`实现了`ChannelManager`接口，提供完整的渠道管理功能。

#### 核心功能

1. **渠道注册与管理**
   ```go
   func (m *DefaultChannelManager) RegisterChannel(channel Channel) error
   func (m *DefaultChannelManager) UnregisterChannel(channelID uint) error
   func (m *DefaultChannelManager) GetChannel(channelID uint) (Channel, error)
   ```

2. **渠道选择与负载均衡**
   ```go
   func (m *DefaultChannelManager) SelectBestChannel(ctx context.Context, channelType model.ChannelType) (Channel, error)
   func (m *DefaultChannelManager) GetAvailableChannels(ctx context.Context, channelType model.ChannelType) []Channel
   ```

3. **消息发送**
   ```go
   func (m *DefaultChannelManager) SendMessage(ctx context.Context, channelID uint, message *model.Message, options *SendOptions) (*SendResult, error)
   ```

4. **健康检查与监控**
   ```go
   func (m *DefaultChannelManager) HealthCheck(ctx context.Context) map[uint]bool
   func (m *DefaultChannelManager) GetAllChannelStats(ctx context.Context) (map[uint]*ChannelStats, error)
   ```

#### 特性

- **线程安全**: 使用读写锁保护并发访问
- **健康检查**: 自动检测渠道健康状态
- **负载均衡**: 基于成功率选择最佳渠道
- **配置热更新**: 支持动态加载渠道配置

### 3. 渠道工厂 (`factory.go`)

`DefaultChannelFactory`实现了`ChannelFactory`接口，负责创建和验证渠道实例。

#### 核心功能

1. **渠道创建**
   ```go
   func (f *DefaultChannelFactory) CreateChannel(config *model.Channel) (Channel, error)
   ```

2. **配置验证**
   ```go
   func (f *DefaultChannelFactory) ValidateConfig(channelType model.ChannelType, config map[string]interface{}) error
   ```

3. **支持的渠道类型**
   ```go
   func (f *DefaultChannelFactory) GetSupportedTypes() []model.ChannelType
   ```

#### 配置模板

提供了完整的配置模板和示例：
- 邮件渠道配置模板
- 短信渠道配置模板  
- Webhook渠道配置模板

### 4. 消息处理器 (`processor.go`)

`MessageProcessor`负责处理从队列出队的消息，实现了完整的消息处理逻辑。

#### 核心功能

1. **消息处理**
   ```go
   func (p *MessageProcessor) HandleMessage(ctx context.Context, queueMessage *queue.QueueMessage) error
   ```

2. **重试机制**
   - 智能重试：在处理器内部处理重试
   - 重试延迟：可配置的重试间隔
   - 重试次数限制：避免无限重试

3. **故障转移**
   ```go
   func (p *MessageProcessor) tryFallbackChannel(ctx context.Context, message *model.Message) error
   ```

4. **状态跟踪**
   - 消息状态更新
   - 发送记录创建
   - 统计信息维护

#### 处理流程

```
1. 接收队列消息
2. 更新消息状态为处理中
3. 选择合适的渠道
4. 执行消息发送
5. 处理发送结果
   ├─ 成功：更新状态为成功
   └─ 失败：
      ├─ 可重试：执行重试逻辑
      ├─ 超过重试次数：尝试备用渠道
      └─ 最终失败：标记为失败
6. 创建发送记录
```

## 具体渠道实现

### 1. 邮件渠道 (`email.go`)

基于SMTP协议的邮件发送实现。

#### 特性
- 支持TLS/SSL加密
- 支持HTML和纯文本邮件
- 支持多收件人
- 自定义邮件头部
- 连接池优化

#### 配置示例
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

#### 核心方法
```go
func (c *EmailChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error)
func (c *EmailChannel) Test(ctx context.Context) error
func (c *EmailChannel) IsHealthy(ctx context.Context) bool
```

### 2. 短信渠道 (`sms.go`)

支持多个短信服务商的短信发送实现。

#### 支持的服务商
- 阿里云短信服务
- 腾讯云短信服务
- 华为云短信服务
- AWS SNS

#### 特性
- 多服务商支持
- 签名验证
- 模板消息支持
- API调用优化

#### 配置示例
```json
{
  "provider": "aliyun",
  "access_key": "your-access-key",
  "secret_key": "your-secret-key",
  "region": "cn-hangzhou",
  "sign_name": "Your Company"
}
```

#### 核心方法
```go
func (c *SMSChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error)
func (c *SMSChannel) sendAliyunSMS(ctx context.Context, message *model.Message, result *SendResult) error
func (c *SMSChannel) sendTencentSMS(ctx context.Context, message *model.Message, result *SendResult) error
```

### 3. Webhook渠道 (`webhook.go`)

基于HTTP/HTTPS的Webhook消息发送实现。

#### 特性
- 支持多种HTTP方法
- 支持自定义请求头
- 支持多种内容类型
- 请求签名验证
- 超时和重试控制

#### 配置示例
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

#### 核心方法
```go
func (c *WebhookChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error)
func (c *WebhookChannel) generateSignature(payload []byte) string
func (c *WebhookChannel) buildFormData(payload *WebhookPayload) string
```

## 错误处理

### 错误类型

1. **渠道错误** (`ChannelError`)
   ```go
   type ChannelError struct {
       ChannelID   uint   `json:"channel_id"`
       ChannelName string `json:"channel_name"`
       Code        string `json:"code"`
       Message     string `json:"message"`
       Temporary   bool   `json:"temporary"`
   }
   ```

2. **临时错误识别**
   - 网络超时
   - 连接拒绝
   - 服务不可用
   - 限流错误

3. **永久错误识别**
   - 认证失败
   - 配置错误
   - 格式错误

### 错误处理策略

1. **临时错误**: 自动重试
2. **永久错误**: 立即失败
3. **未知错误**: 按临时错误处理

## 监控与统计

### 渠道级统计
- 总发送数量
- 成功/失败数量
- 成功率
- 平均延迟
- 最后发送时间
- 最后错误信息

### 消息级记录
- 发送记录 (`SendRecord`)
- 尝试次数
- 响应代码和消息
- 处理时间

## 扩展指南

### 添加新渠道

1. **实现Channel接口**
   ```go
   type NewChannel struct {
       *BaseChannel
       config *NewChannelConfig
   }
   
   func (c *NewChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
       // 实现发送逻辑
   }
   ```

2. **在工厂中注册**
   ```go
   func (f *DefaultChannelFactory) CreateChannel(config *model.Channel) (Channel, error) {
       switch config.Type {
       case model.ChannelTypeNew:
           return NewNewChannel(config)
       }
   }
   ```

3. **添加配置验证**
   ```go
   func ValidateNewChannelConfig(config map[string]interface{}) error {
       // 验证配置
   }
   ```

### 自定义处理逻辑

可以通过实现`MessageHandler`接口来自定义消息处理逻辑：

```go
type CustomHandler struct{}

func (h *CustomHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    // 自定义处理逻辑
    return nil
}
```

## 最佳实践

1. **配置管理**: 使用环境变量或配置文件管理敏感信息
2. **连接池**: 复用连接减少开销
3. **超时设置**: 合理设置超时时间
4. **错误处理**: 区分临时和永久错误
5. **监控告警**: 设置渠道健康状态监控
6. **性能优化**: 使用异步处理提高吞吐量

## 性能考虑

1. **并发控制**: 每个渠道可配置最大并发数
2. **连接复用**: HTTP客户端连接池
3. **批量处理**: 支持批量消息发送（部分渠道）
4. **缓存优化**: 缓存渠道配置和统计信息

## 安全考虑

1. **认证信息**: 安全存储API密钥和密码
2. **传输加密**: 使用TLS/SSL加密传输
3. **签名验证**: Webhook请求签名验证
4. **访问控制**: 限制渠道访问权限

## 代码示例

### 基本使用示例

```go
package main

import (
    "context"
    "multi-message-system/internal/model"
    "multi-message-system/pkg/channels"
)

func main() {
    // 创建渠道工厂
    factory := channels.NewDefaultChannelFactory()

    // 创建渠道管理器
    manager := channels.NewDefaultChannelManager(factory)

    // 创建邮件渠道配置
    emailConfig := &model.Channel{
        Type: model.ChannelTypeEmail,
        Name: "Gmail SMTP",
        AuthConfig: map[string]interface{}{
            "host":     "smtp.gmail.com",
            "port":     587,
            "username": "your-email@gmail.com",
            "password": "your-app-password",
            "use_tls":  true,
        },
        Enabled: true,
    }

    // 创建渠道实例
    emailChannel, err := factory.CreateChannel(emailConfig)
    if err != nil {
        panic(err)
    }

    // 注册渠道
    err = manager.RegisterChannel(emailChannel)
    if err != nil {
        panic(err)
    }

    // 发送消息
    message := &model.Message{
        Title:       "Test Email",
        Content:     "This is a test email",
        Recipient:   "recipient@example.com",
        ChannelType: model.ChannelTypeEmail,
    }

    ctx := context.Background()
    result, err := manager.SendMessage(ctx, emailChannel.GetID(), message, nil)
    if err != nil {
        panic(err)
    }

    if result.Success {
        fmt.Println("Email sent successfully!")
    }
}
```

### 自定义渠道实现示例

```go
package channels

import (
    "context"
    "fmt"
    "time"
    "multi-message-system/internal/model"
)

// CustomChannel 自定义渠道示例
type CustomChannel struct {
    *BaseChannel
    config *CustomConfig
}

type CustomConfig struct {
    APIKey   string `json:"access_key"`
    Endpoint string `json:"endpoint"`
    Timeout  int    `json:"timeout"`
}

// NewCustomChannel 创建自定义渠道
func NewCustomChannel(channelConfig *model.Channel) (*CustomChannel, error) {
    config, err := parseCustomConfig(channelConfig.AuthConfig)
    if err != nil {
        return nil, err
    }

    return &CustomChannel{
        BaseChannel: NewBaseChannel(channelConfig),
        config:      config,
    }, nil
}

// Send 实现发送方法
func (c *CustomChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
    startTime := time.Now()

    result := &SendResult{
        ChannelID:    c.GetID(),
        MessageID:    message.ID,
        SentAt:       startTime,
        ResponseData: make(map[string]interface{}),
    }

    // 实现具体的发送逻辑
    err := c.sendToCustomAPI(ctx, message)
    result.Duration = time.Since(startTime)

    if err != nil {
        result.Success = false
        result.Error = err.Error()
        result.ResponseCode = "SEND_FAILED"

        c.UpdateStats(result)
        return result, err
    }

    result.Success = true
    result.ResponseCode = "SENT"
    result.ResponseMsg = "Message sent successfully"

    c.UpdateStats(result)
    return result, nil
}

// Test 实现测试方法
func (c *CustomChannel) Test(ctx context.Context) error {
    // 实现连接测试逻辑
    return nil
}

// IsHealthy 实现健康检查
func (c *CustomChannel) IsHealthy(ctx context.Context) bool {
    // 实现健康检查逻辑
    return true
}

func (c *CustomChannel) sendToCustomAPI(ctx context.Context, message *model.Message) error {
    // 实现具体的API调用逻辑
    return nil
}

func parseCustomConfig(authConfig model.JSON) (*CustomConfig, error) {
    // 实现配置解析逻辑
    return &CustomConfig{}, nil
}
```

### 消息处理器使用示例

```go
package main

import (
    "context"
    "multi-message-system/pkg/channels"
    "multi-message-system/pkg/queue"
)

func main() {
    // 创建消息处理器
    options := &channels.ProcessorOptions{
        MaxRetries:      3,
        RetryDelay:      time.Second * 5,
        ProcessTimeout:  time.Minute * 2,
        EnableFallback:  true,
        FallbackChannel: 2, // 备用渠道ID
    }

    processor := channels.NewMessageProcessor(
        channelManager,
        messageRepo,
        options,
    )

    // 处理队列消息
    queueMessage := &queue.QueueMessage{
        ID:      "msg_001",
        Message: message,
        RetryCount: 0,
    }

    ctx := context.Background()
    err := processor.HandleMessage(ctx, queueMessage)
    if err != nil {
        // 处理错误
    }
}
```

## 配置参考

### 完整的渠道配置示例

#### 邮件渠道完整配置
```json
{
  "id": 1,
  "type": "email",
  "name": "Gmail SMTP",
  "description": "Gmail SMTP email service",
  "auth_config": {
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "your-email@gmail.com",
    "password": "your-app-password",
    "from": "noreply@yourcompany.com",
    "use_tls": true,
    "use_ssl": false
  },
  "settings": {
    "timeout": 30,
    "connection_pool_size": 10
  },
  "max_concurrency": 5,
  "timeout": 30,
  "max_retries": 3,
  "enabled": true
}
```

#### 短信渠道完整配置
```json
{
  "id": 2,
  "type": "sms",
  "name": "Aliyun SMS",
  "description": "Aliyun SMS service",
  "auth_config": {
    "provider": "aliyun",
    "access_key": "your-access-key",
    "secret_key": "your-secret-key",
    "region": "cn-hangzhou",
    "sign_name": "Your Company",
    "endpoint": "https://dysmsapi.aliyuncs.com"
  },
  "settings": {
    "timeout": 30,
    "template_code": "SMS_123456789"
  },
  "max_concurrency": 10,
  "timeout": 30,
  "max_retries": 3,
  "enabled": true
}
```

#### Webhook渠道完整配置
```json
{
  "id": 3,
  "type": "webhook",
  "name": "API Webhook",
  "description": "HTTP webhook for API notifications",
  "auth_config": {
    "url": "https://api.example.com/webhook",
    "secret": "webhook-secret-key",
    "headers": {
      "Authorization": "Bearer your-token",
      "X-API-Version": "v1"
    }
  },
  "settings": {
    "method": "POST",
    "content_type": "application/json",
    "timeout": 30,
    "max_retries": 3,
    "verify_ssl": true
  },
  "max_concurrency": 5,
  "timeout": 30,
  "max_retries": 3,
  "enabled": true
}
```

## 故障排除

### 常见问题及解决方案

1. **邮件发送失败**
   ```
   错误: authentication failed
   解决: 检查用户名密码，确保启用了应用专用密码
   ```

2. **短信发送失败**
   ```
   错误: signature verification failed
   解决: 检查AccessKey和SecretKey，确保签名算法正确
   ```

3. **Webhook调用失败**
   ```
   错误: connection timeout
   解决: 检查目标URL可达性，调整超时设置
   ```

4. **渠道健康检查失败**
   ```
   错误: channel unhealthy
   解决: 检查网络连接和服务状态，重新配置渠道
   ```

### 调试技巧

1. **启用详细日志**
   ```go
   logger.SetLevel(logger.DEBUG)
   ```

2. **检查渠道统计**
   ```go
   stats, err := manager.GetChannelStats(ctx, channelID)
   fmt.Printf("Success Rate: %.2f%%\n", stats.SuccessRate)
   ```

3. **测试渠道连接**
   ```go
   err := manager.TestChannel(ctx, channelID)
   if err != nil {
       fmt.Printf("Channel test failed: %v\n", err)
   }
   ```

## 版本历史

- **v1.0.0**: 初始版本，支持邮件、短信、Webhook渠道
- **v1.1.0**: 添加渠道健康检查和统计功能
- **v1.2.0**: 优化重试机制和故障转移
- **v1.3.0**: 添加配置热更新和负载均衡

## 贡献指南

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。
