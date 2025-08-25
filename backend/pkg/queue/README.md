# 消息队列系统

基于Redis的高性能消息队列系统，支持优先级调度、平滑加权轮询算法和动态工作者管理。

## 🚀 核心特性

### 1. 平滑加权轮询调度
- **真正的优先级保证**: 高优先级消息优先处理
- **平滑调度**: 避免低优先级消息被完全饿死
- **动态权重调整**: 支持运行时调整队列权重
- **紧急消息处理**: 紧急消息可临时提升处理权重

### 2. 智能工作者管理
- **动态工作者调整**: 根据队列长度自动调整工作者数量
- **资源优化**: 基于权重比例分配工作者资源
- **健康监控**: 自动检测和重启异常工作者

### 3. 可靠性保证
- **消息确认机制**: ACK/NACK确保消息不丢失
- **可见性超时**: 防止消息处理超时
- **重试机制**: 指数退避的智能重试
- **死信队列**: 处理无法处理的消息

### 4. 完整监控
- **实时统计**: 队列长度、处理数量、工作者状态
- **性能指标**: 处理速度、成功率、失败率
- **健康检查**: 队列和工作者健康状态监控

## 📋 队列类型

系统预定义了以下优先级队列：

| 队列名称 | 优先级 | 默认权重 | 用途 |
|---------|--------|----------|------|
| `urgent_priority` | 紧急 | 20 | 系统告警、紧急通知 |
| `high_priority` | 高 | 10 | 重要业务消息 |
| `medium_priority` | 中 | 5 | 常规业务消息 |
| `low_priority` | 低 | 2 | 营销消息、日志 |
| `message_processing` | 默认 | - | 未指定优先级的消息 |
| `scheduled_messages` | - | - | 定时消息 |
| `retry_queue` | - | - | 重试消息 |
| `dead_letter_queue` | - | - | 死信消息 |

## 🔧 配置说明

### 基础配置
```yaml
queue:
  default_workers: 10              # 默认工作者数量
  max_retries: 3                   # 最大重试次数
  retry_delay: 30s                 # 重试延迟
  visibility_timeout: 300s         # 可见性超时
  max_message_size: 1024           # 最大消息大小(KB)
```

### 优先级调度配置
```yaml
queue:
  enable_priority_scheduler: true  # 启用优先级调度器
  
  scheduler_config:
    schedule_interval: 100ms       # 调度间隔
    worker_adjust_interval: 5s     # 工作者调整间隔
    max_total_workers: 50          # 最大总工作者数
    min_workers_per_queue: 1       # 每队列最小工作者数
    
    # 队列权重配置
    queue_weights:
      urgent_priority: 20
      high_priority: 10
      medium_priority: 5
      low_priority: 2
```

### 自定义消息处理器
```go
// 实现MessageHandler接口
type CustomHandler struct{}

func (h *CustomHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
    // 处理消息逻辑
    fmt.Printf("Processing: %s\n", message.Message.Content)
    
    // 模拟处理时间
    time.Sleep(100 * time.Millisecond)
    
    return nil
}

// 注册处理器
handler := &CustomHandler{}
// 处理器注册逻辑...
```

## 📊 监控和统计

### 调度器统计
```go
stats, err := manager.GetSchedulerStats(ctx)
if err == nil {
    fmt.Printf("Total Workers: %d/%d\n", stats.TotalWorkers, stats.MaxWorkers)
    
    for queueName, queueStats := range stats.QueueStats {
        fmt.Printf("Queue: %s\n", queueName)
        fmt.Printf("  Weight: %d\n", queueStats.Weight)
        fmt.Printf("  Workers: %d/%d\n", queueStats.CurrentWorkers, queueStats.MaxWorkers)
        fmt.Printf("  Length: %d\n", queueStats.QueueLength)
        fmt.Printf("  Processing: %d\n", queueStats.ProcessingCount)
    }
}
```

### 队列统计
```go
queueStats, err := manager.GetQueueStats(ctx)
if err == nil {
    for name, stats := range queueStats {
        fmt.Printf("Queue %s: Length=%d, Processing=%d\n", 
            name, stats.Length, stats.Processing)
    }
}
```

### 工作者统计
```go
workerStats := manager.GetWorkerStats()
for id, stats := range workerStats {
    fmt.Printf("Worker %s: Processed=%d, Success=%d, Failed=%d\n",
        id, stats.ProcessedCount, stats.SuccessCount, stats.FailedCount)
}
```

## 🧪 测试

运行测试：
```bash
# 运行所有测试
go test ./pkg/queue -v

# 运行特定测试
go test ./pkg/queue -v -run TestQueueBasicOperations

# 运行示例
go run examples/queue_example.go
```

## 🔄 消息生命周期

```
Producer → EnqueueMessageWithPriority() → Priority Queue → Scheduler → Worker → Handler → ACK/NACK
                                                                                    ↓
                                                                              Success/Retry/DLQ
```

## ⚡ 性能特点

- **高吞吐量**: 基于Redis的高性能数据结构
- **低延迟**: 优化的调度算法和工作者管理
- **可扩展**: 支持动态调整工作者数量
- **内存效率**: 智能的资源分配和回收

## 🛠️ 故障处理

### 常见问题
1. **Redis连接失败**: 检查Redis服务状态和连接配置
2. **消息处理超时**: 调整`visibility_timeout`配置
3. **队列积压**: 增加工作者数量或调整权重
4. **内存使用过高**: 检查消息大小和队列长度限制

### 监控指标
- 队列长度超过1000时发出警告
- 处理中消息数量超过100时发出警告
- 失败消息数量超过50时发出错误

## 📝 最佳实践

1. **合理设置权重**: 根据业务重要性设置队列权重
2. **监控队列健康**: 定期检查队列统计信息
3. **处理器幂等性**: 确保消息处理器支持重复处理
4. **错误处理**: 实现完善的错误处理和重试逻辑
5. **资源限制**: 设置合理的工作者数量和消息大小限制

# 架构说明

## 消息队列架构对比

```mermaid
graph TB
    Producer[消息生产者] --> Decision{选择队列模式}
    
    %% 传统队列分支
    Decision -->|传统模式| Traditional[传统队列架构]
    Traditional --> TQ1[message_processing队列]
    Traditional --> TQ2[high_priority队列]
    Traditional --> TQ3[scheduled_messages队列]
    
    TQ1 --> TW1[专属工作者池1]
    TQ2 --> TW2[专属工作者池2]
    TQ3 --> TW3[专属工作者池3]
    
    TW1 --> TH1[专属处理器1]
    TW2 --> TH2[专属处理器2]
    TW3 --> TH3[专属处理器3]
    
    %% 优先队列分支
    Decision -->|优先级模式| Priority[优先队列架构]
    Priority --> PQ1[urgent_priority<br/>权重20]
    Priority --> PQ2[high_priority<br/>权重10]
    Priority --> PQ3[medium_priority<br/>权重5]
    Priority --> PQ4[low_priority<br/>权重2]
    
    PQ1 --> Scheduler[优先级调度器]
    PQ2 --> Scheduler
    PQ3 --> Scheduler
    PQ4 --> Scheduler
    
    Scheduler --> SharedPool[共享工作者池]
    SharedPool --> PW1[Priority Worker 1]
    SharedPool --> PW2[Priority Worker 2]
    SharedPool --> PW3[Priority Worker N]
    
    PW1 --> Handler[动态消息处理器]
    PW2 --> Handler
    PW3 --> Handler
    
    %% 样式
    classDef traditional fill:#74b9ff,stroke:#0984e3,stroke-width:2px
    classDef priority fill:#00b894,stroke:#00a085,stroke-width:2px
    classDef urgent fill:#ff6b6b,stroke:#d63031,stroke-width:2px
    classDef high fill:#fd79a8,stroke:#e84393,stroke-width:2px
    classDef medium fill:#fdcb6e,stroke:#e17055,stroke-width:2px
    classDef low fill:#6c5ce7,stroke:#5f3dc4,stroke-width:2px
    
    class Traditional,TQ1,TQ2,TQ3,TW1,TW2,TW3,TH1,TH2,TH3 traditional
    class Priority,Scheduler,SharedPool,PW1,PW2,PW3,Handler priority
    class PQ1 urgent
    class PQ2 high
    class PQ3 medium
    class PQ4 low

```

## 工作者工作流程对别

```mermaid
flowchart TD
    %% 传统工作者流程
    subgraph Traditional ["传统工作者流程"]
        T1[工作者启动] --> T2[绑定到特定队列]
        T2 --> T3[从绑定队列获取消息]
        T3 --> T4{有消息?}
        T4 -->|是| T5[处理消息]
        T4 -->|否| T6[休眠100ms]
        T5 --> T7[ACK/NACK]
        T7 --> T3
        T6 --> T3
    end
    
    %% 优先级工作者流程
    subgraph Priority ["优先级工作者流程"]
        P1[工作者启动] --> P2[从调度器获取队列名]
        P2 --> P3{获取到队列?}
        P3 -->|是| P4[获取队列实例]
        P3 -->|否| P5[休眠100ms]
        P4 --> P6[从动态队列获取消息]
        P6 --> P7{有消息?}
        P7 -->|是| P8[更新当前队列标记]
        P7 -->|否| P9[休眠100ms]
        P8 --> P10[处理消息]
        P10 --> P11[ACK/NACK]
        P11 --> P12[清除队列标记]
        P12 --> P2
        P5 --> P2
        P9 --> P2
    end
    
    %% 调度器算法
    subgraph Scheduler ["平滑加权轮询算法"]
        S1[增加当前权重] --> S2[选择最大权重队列]
        S2 --> S3[减少被选中队列权重]
        S3 --> S4[返回队列名]
    end
    
    classDef traditional fill:#74b9ff,stroke:#0984e3,stroke-width:2px
    classDef priority fill:#00b894,stroke:#00a085,stroke-width:2px
    classDef scheduler fill:#fd79a8,stroke:#e84393,stroke-width:2px
    
    class Traditional traditional
    class Priority priority
    class Scheduler scheduler
```

## 平滑加权调度实例图
```mermaid
graph LR
    subgraph "权重配置"
        A[urgent: 权重20]
        B[high: 权重10] 
        C[medium: 权重5]
        D[low: 权重2]
    end
    
    subgraph "第1次调度"
        A1[urgent: 20] --> Selected1[选择urgent]
        B1[high: 10]
        C1[medium: 5]
        D1[low: 2]
        Selected1 --> Result1[urgent: -17]
    end
    
    subgraph "第2次调度"
        A2[urgent: 3] 
        B2[high: 20] --> Selected2[选择high]
        C2[medium: 10]
        D2[low: 4]
        Selected2 --> Result2[high: -17]
    end
    
    subgraph "第3次调度"
        A3[urgent: 23] --> Selected3[选择urgent]
        B3[high: -7]
        C3[medium: 15]
        D3[low: 6]
        Selected3 --> Result3[urgent: -14]
    end
    
    A --> A1
    B --> B1
    C --> C1
    D --> D1
    
    Result1 --> A2
    B1 --> B2
    C1 --> C2
    D1 --> D2
    
    Result2 --> A3
    Result2 --> B3
    C2 --> C3
    D2 --> D3
    
    classDef urgent fill:#ff6b6b,stroke:#d63031,stroke-width:2px
    classDef high fill:#fd79a8,stroke:#e84393,stroke-width:2px
    classDef medium fill:#fdcb6e,stroke:#e17055,stroke-width:2px
    classDef low fill:#6c5ce7,stroke:#5f3dc4,stroke-width:2px
    classDef selected fill:#00b894,stroke:#00a085,stroke-width:3px
    
    class A,A1,A2,A3,Result1,Result3 urgent
    class B,B1,B2,B3,Result2 high
    class C,C1,C2,C3 medium
    class D,D1,D2,D3 low
    class Selected1,Selected2,Selected3 selected
```