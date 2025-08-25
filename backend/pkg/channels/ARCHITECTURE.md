# 渠道系统架构详解

## 架构概述

多渠道消息系统采用分层架构设计，通过清晰的职责分离和接口抽象，实现了高度可扩展和可维护的消息发送平台。

## 核心组件关系

### 1. 消息处理器 (MessageProcessor)

消息处理器是系统的核心组件，负责协调整个消息发送流程。

#### 职责
- **消息接收**: 从Redis队列接收待处理消息
- **状态管理**: 更新消息处理状态（处理中、成功、失败）
- **渠道协调**: 与渠道管理器协作选择和调用渠道
- **重试控制**: 实现智能重试机制，避免队列重复入队
- **故障转移**: 在主渠道失败时尝试备用渠道
- **记录创建**: 创建详细的发送记录用于审计和统计

#### 与其他组件的关系

```mermaid
graph LR
    subgraph "消息处理器核心流程"
        A[接收队列消息] --> B[更新状态为处理中]
        B --> C[调用渠道管理器]
        C --> D{发送结果}
        D -->|成功| E[更新为成功状态]
        D -->|失败| F{可以重试?}
        F -->|是| G[等待重试延迟]
        G --> C
        F -->|否| H{有备用渠道?}
        H -->|是| I[尝试备用渠道]
        I --> C
        H -->|否| J[标记为失败]
        E --> K[创建发送记录]
        J --> K
    end
```

#### 关键设计决策

1. **内部重试机制**: 重试逻辑在处理器内部实现，避免消息重新入队造成的队列阻塞
2. **状态跟踪**: 每个处理步骤都有对应的状态更新，确保消息状态的准确性
3. **错误隔离**: 处理器不会因为单个消息的失败而影响其他消息的处理

### 2. 渠道管理器 (ChannelManager)

渠道管理器是渠道系统的中央控制器，负责渠道的生命周期管理和消息路由。

#### 核心功能模块

```mermaid
graph TB
    subgraph "渠道管理器"
        subgraph "注册管理"
            A1[渠道注册表]
            A2[注册/注销API]
            A3[配置热更新]
        end
        
        subgraph "路由选择"
            B1[类型筛选]
            B2[健康检查]
            B3[负载均衡]
            B4[最佳渠道选择]
        end
        
        subgraph "监控统计"
            C1[统计收集]
            C2[性能监控]
            C3[健康状态]
        end
        
        subgraph "消息发送"
            D1[发送协调]
            D2[超时控制]
            D3[结果处理]
        end
    end
    
    A1 --> B1
    B1 --> B2
    B2 --> B3
    B3 --> B4
    B4 --> D1
    D1 --> D3
    D3 --> C1
```

#### 渠道选择策略

1. **类型匹配**: 根据消息类型筛选对应的渠道
2. **健康检查**: 过滤掉不健康的渠道
3. **负载均衡**: 基于成功率和延迟选择最佳渠道
4. **故障转移**: 支持配置备用渠道

#### 线程安全设计

```go
type DefaultChannelManager struct {
    channels map[uint]Channel  // 渠道注册表
    mutex    sync.RWMutex     // 读写锁保护
    factory  ChannelFactory   // 渠道工厂
}
```

- 使用读写锁保护并发访问
- 读操作（获取渠道、统计信息）使用读锁
- 写操作（注册、注销渠道）使用写锁

### 3. 渠道工厂 (ChannelFactory)

渠道工厂负责渠道实例的创建和配置验证，实现了工厂模式。

#### 设计模式

```mermaid
classDiagram
    class ChannelFactory {
        <<interface>>
        +CreateChannel(config) Channel
        +ValidateConfig(type, config) error
        +GetSupportedTypes() []ChannelType
        +GetConfigTemplates() []Template
    }
    
    class DefaultChannelFactory {
        +CreateChannel(config) Channel
        +ValidateConfig(type, config) error
    }
    
    class EmailChannel {
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
    }
    
    class SMSChannel {
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
    }
    
    class WebhookChannel {
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
    }
    
    ChannelFactory <|-- DefaultChannelFactory
    DefaultChannelFactory --> EmailChannel : creates
    DefaultChannelFactory --> SMSChannel : creates
    DefaultChannelFactory --> WebhookChannel : creates
```

#### 配置验证机制

1. **类型验证**: 检查配置字段的数据类型
2. **必需字段**: 验证必需配置项是否存在
3. **格式验证**: 验证URL、邮箱等格式
4. **取值范围**: 检查数值配置的合理范围

### 4. 具体渠道实现

每个具体渠道都实现了统一的Channel接口，但内部实现各不相同。

#### 渠道继承结构

```mermaid
classDiagram
    class Channel {
        <<interface>>
        +GetType() ChannelType
        +GetName() string
        +GetID() uint
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
        +GetConfig() Channel
        +UpdateConfig(config) error
        +GetStats(ctx) ChannelStats
    }
    
    class BaseChannel {
        #config Channel
        #stats ChannelStats
        #mutex sync.RWMutex
        +GetType() ChannelType
        +GetName() string
        +GetID() uint
        +GetConfig() Channel
        +UpdateConfig(config) error
        +GetStats(ctx) ChannelStats
        #UpdateStats(result) void
    }
    
    class EmailChannel {
        -dialer gomail.Dialer
        -config EmailConfig
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
    }
    
    class SMSChannel {
        -httpClient http.Client
        -config SMSConfig
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
        -sendAliyunSMS() error
        -sendTencentSMS() error
    }
    
    class WebhookChannel {
        -httpClient http.Client
        -config WebhookConfig
        +Send(ctx, message) SendResult
        +Test(ctx) error
        +IsHealthy(ctx) bool
        -generateSignature() string
    }
    
    Channel <|-- BaseChannel
    BaseChannel <|-- EmailChannel
    BaseChannel <|-- SMSChannel
    BaseChannel <|-- WebhookChannel
```

#### 基础渠道 (BaseChannel)

提供所有渠道的通用功能：
- 配置管理
- 统计信息维护
- 线程安全的状态更新
- 基础方法实现

## 数据流向分析

### 消息发送数据流

```mermaid
flowchart TD
    A[客户端请求] --> B[API接口验证]
    B --> C[消息对象创建]
    C --> D[保存到数据库]
    D --> E[加入Redis队列]
    
    E --> F[队列工作者]
    F --> G[消息处理器]
    G --> H[更新状态: 处理中]
    
    H --> I[渠道管理器]
    I --> J{渠道选择}
    J --> K[邮件渠道]
    J --> L[短信渠道]
    J --> M[Webhook渠道]
    
    K --> N[SMTP发送]
    L --> O[API调用]
    M --> P[HTTP请求]
    
    N --> Q{发送结果}
    O --> Q
    P --> Q
    
    Q -->|成功| R[更新状态: 成功]
    Q -->|失败| S{可重试?}
    
    S -->|是| T[重试逻辑]
    T --> I
    S -->|否| U[更新状态: 失败]
    
    R --> V[创建发送记录]
    U --> V
    V --> W[完成处理]
```

### 配置管理数据流

```mermaid
flowchart LR
    A[配置文件/数据库] --> B[渠道仓库]
    B --> C[消息发送服务]
    C --> D[渠道管理器]
    D --> E[渠道工厂]
    E --> F[配置验证]
    F --> G[渠道实例创建]
    G --> H[渠道注册]
    H --> I[可用渠道池]
```

## 扩展性设计

### 1. 新渠道类型扩展

添加新渠道类型的步骤：

1. **定义渠道类型**
```go
const ChannelTypeNewType model.ChannelType = "new_type"
```

2. **实现Channel接口**
```go
type NewTypeChannel struct {
    *BaseChannel
    config *NewTypeConfig
}

func (c *NewTypeChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
    // 实现发送逻辑
}
```

3. **在工厂中注册**
```go
func (f *DefaultChannelFactory) CreateChannel(config *model.Channel) (Channel, error) {
    switch config.Type {
    case model.ChannelTypeNewType:
        return NewNewTypeChannel(config)
    }
}
```

4. **添加配置验证**
```go
func ValidateNewTypeConfig(config map[string]interface{}) error {
    // 验证配置
}
```

### 2. 处理策略扩展

可以通过实现MessageHandler接口来自定义处理策略：

```go
type CustomMessageHandler struct {
    channelManager ChannelManager
    customLogic    CustomLogic
}

func (h *CustomMessageHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    // 自定义处理逻辑
    return h.customLogic.Process(message)
}
```

### 3. 负载均衡策略扩展

可以扩展渠道选择策略：

```go
type LoadBalancingStrategy interface {
    SelectChannel(channels []Channel) Channel
}

type RoundRobinStrategy struct{}
type WeightedStrategy struct{}
type LatencyBasedStrategy struct{}
```

## 性能优化

### 1. 连接池管理

```go
// HTTP客户端连接池
httpClient := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// SMTP连接池
smtpPool := &sync.Pool{
    New: func() interface{} {
        return gomail.NewDialer(host, port, username, password)
    },
}
```

### 2. 并发控制

```go
// 渠道级别并发控制
type ChannelSemaphore struct {
    semaphore chan struct{}
}

func (s *ChannelSemaphore) Acquire() {
    s.semaphore <- struct{}{}
}

func (s *ChannelSemaphore) Release() {
    <-s.semaphore
}
```

### 3. 缓存策略

- **配置缓存**: 缓存渠道配置减少数据库访问
- **统计缓存**: 缓存统计信息提高查询性能
- **健康状态缓存**: 缓存健康检查结果避免频繁检测

## 监控和可观测性

### 1. 指标收集

```go
type ChannelMetrics struct {
    TotalRequests    prometheus.Counter
    SuccessRequests  prometheus.Counter
    FailedRequests   prometheus.Counter
    RequestDuration  prometheus.Histogram
    ChannelHealth    prometheus.Gauge
}
```

### 2. 日志记录

- **结构化日志**: 使用JSON格式记录关键信息
- **链路追踪**: 通过RequestID追踪消息处理链路
- **错误分类**: 区分临时错误和永久错误

### 3. 告警规则

- 渠道成功率低于阈值
- 平均延迟超过阈值
- 连续失败次数超过阈值
- 队列积压超过阈值

## 安全考虑

### 1. 认证信息保护

- 使用环境变量存储敏感信息
- 支持密钥轮换
- 加密存储配置信息

### 2. 传输安全

- 强制使用TLS/SSL加密
- 证书验证
- 签名验证

### 3. 访问控制

- 基于角色的权限控制
- API密钥管理
- 审计日志记录

通过这种分层架构设计，系统实现了高度的模块化和可扩展性，每个组件都有明确的职责边界，便于维护和扩展。
