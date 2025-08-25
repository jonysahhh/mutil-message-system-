# 请求日志中间件文档

## 概述

请求日志中间件 (`RequestParamsLoggingMiddleware`) 是一个全局中间件，用于详细记录HTTP请求的参数、状态码和执行耗时。它提供了完整的请求生命周期日志记录，帮助开发者进行调试、监控和性能分析。

## 功能特性

### 🚀 请求开始日志

记录请求开始时的详细信息：

- **基本信息**: 请求方法、路径、客户端IP、User-Agent
- **查询参数**: URL查询字符串参数
- **路径参数**: 路由路径参数
- **请求头**: 过滤敏感信息后的请求头
- **请求体**: JSON/表单数据（有大小限制）
- **用户信息**: 已认证用户的ID和用户名
- **时间戳**: 请求开始时间

### ✅ 请求结束日志

记录请求完成时的详细信息：

- **响应信息**: 状态码、响应大小
- **性能指标**: 执行耗时（毫秒和可读格式）
- **用户信息**: 用户ID和用户名
- **错误信息**: 请求处理过程中的错误
- **时间戳**: 请求完成时间

### 🎨 智能日志级别

根据HTTP状态码自动选择合适的日志级别和图标：

- **2xx**: ✅ INFO级别 - 请求成功
- **3xx**: ↩️ INFO级别 - 重定向
- **4xx**: ⚠️ WARN级别 - 客户端错误
- **5xx**: ❌ ERROR级别 - 服务器错误

### 🐌 性能监控

- 自动检测慢请求（超过5秒）
- 发出性能警告日志
- 提供详细的耗时统计

### 🔒 安全特性

- 自动过滤敏感请求头（Authorization、Cookie等）
- 限制请求体日志大小（最大2KB）
- 支持JSON格式化输出

## 使用方法

### 1. 在路由中注册中间件

```go
// 在 router.go 中添加
r.Use(middleware.RequestParamsLoggingMiddleware())
```

### 2. 中间件顺序

建议的中间件顺序：

```go
// 全局中间件
r.Use(gin.Recovery())                                    // 1. 恢复中间件
r.Use(middleware.CORSMiddleware())                      // 2. 跨域中间件
r.Use(middleware.RequestParamsLoggingMiddleware())      // 3. 详细请求日志
r.Use(middleware.LoggingMiddleware())                   // 4. 基础日志中间件
r.Use(middleware.APIRateLimitMiddleware())              // 5. 限流中间件
```

## 日志格式示例

### 请求开始日志

```json
{
  "level": "info",
  "msg": "🚀 Request started",
  "request_id": "req_abc123",
  "method": "POST",
  "path": "/api/v1/messages",
  "client_ip": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "timestamp": "2024-12-12T10:30:00Z",
  "query_params": {
    "page": "1",
    "limit": "10"
  },
  "path_params": {
    "id": "12345"
  },
  "headers": {
    "Content-Type": "application/json",
    "Accept": "application/json",
    "X-Client-Version": "1.2.3"
  },
  "body": {
    "title": "Test Message",
    "content": "Hello World",
    "recipient": "user@example.com"
  },
  "user_id": "user_12345",
  "username": "john_doe"
}
```

### 请求结束日志

```json
{
  "level": "info",
  "msg": "✅ Request completed successfully",
  "request_id": "req_abc123",
  "method": "POST",
  "path": "/api/v1/messages",
  "status_code": 201,
  "duration_ms": 150,
  "duration": "150ms",
  "client_ip": "192.168.1.100",
  "timestamp": "2024-12-12T10:30:00Z",
  "response_size": 256,
  "user_id": "user_12345",
  "username": "john_doe"
}
```

### 错误请求日志

```json
{
  "level": "warn",
  "msg": "⚠️ Request failed (client error)",
  "request_id": "req_def456",
  "method": "GET",
  "path": "/api/v1/nonexistent",
  "status_code": 404,
  "duration_ms": 5,
  "duration": "5ms",
  "client_ip": "192.168.1.100",
  "timestamp": "2024-12-12T10:31:00Z",
  "errors": ["route not found"]
}
```

### 慢请求警告

```json
{
  "level": "warn",
  "msg": "🐌 Slow request detected",
  "request_id": "req_ghi789",
  "path": "/api/v1/slow-endpoint",
  "duration": "6.2s",
  "threshold": "5s"
}
```

## 配置选项

### 敏感头部过滤

默认过滤以下敏感头部：
- `authorization`
- `cookie`
- `x-api-key`
- `x-auth-token`
- `password`
- `secret`
- `token`

### 请求体记录条件

只记录满足以下条件的请求体：
- HTTP方法为 POST、PUT、PATCH
- Content-Type 为以下之一：
  - `application/json`
  - `application/x-www-form-urlencoded`
  - `multipart/form-data`
- 大小不超过2KB（超过会截断）

### 性能阈值

- 慢请求阈值：5秒
- 请求体大小限制：2048字节
- JSON格式化：自动检测和格式化

## 最佳实践

### 1. 生产环境配置

```go
// 生产环境可能需要调整日志级别
logger.Init("warn", "json") // 只记录警告和错误

// 或者使用环境变量控制
if os.Getenv("ENV") == "production" {
    logger.Init("info", "json")
} else {
    logger.Init("debug", "text")
}
```

### 2. 请求ID追踪

中间件会自动生成或使用现有的请求ID：

```go
// 客户端可以提供请求ID
req.Header.Set("X-Request-ID", "custom-request-id")

// 或者中间件自动生成
// 在后续处理中可以获取：
requestID := c.GetString("request_id")
```

### 3. 用户信息记录

在认证中间件中设置用户信息：

```go
// 在认证中间件中
c.Set("user_id", user.ID)
c.Set("username", user.Username)

// 请求日志中间件会自动记录这些信息
```

### 4. 自定义元数据

可以在处理函数中添加自定义信息：

```go
func MyHandler(c *gin.Context) {
    // 添加业务相关信息
    c.Set("business_type", "order")
    c.Set("operation", "create")
    
    // 处理业务逻辑...
}
```

## 性能考虑

### 1. 日志级别控制

```go
// 开发环境：记录所有信息
logger.Init("debug", "text")

// 测试环境：记录信息和警告
logger.Init("info", "json")

// 生产环境：只记录警告和错误
logger.Init("warn", "json")
```

### 2. 请求体大小限制

- 自动限制请求体日志大小为2KB
- 超过限制会截断并显示总大小
- 避免大文件上传影响日志性能

### 3. 异步日志写入

```go
// 可以配置异步日志写入提高性能
logger.SetAsync(true)
```

## 故障排除

### 1. 日志过多

如果日志量过大，可以：
- 提高日志级别（info -> warn -> error）
- 添加路径过滤器
- 使用采样日志

### 2. 敏感信息泄露

确保敏感信息被正确过滤：
- 检查 `isSensitiveHeader` 函数
- 添加新的敏感关键词
- 验证请求体过滤逻辑

### 3. 性能影响

如果中间件影响性能：
- 减少请求体记录
- 提高慢请求阈值
- 使用异步日志写入

## 监控和告警

### 1. 基于日志的监控

可以基于日志建立监控指标：
- 请求量统计
- 错误率监控
- 响应时间分布
- 慢请求统计

### 2. 告警规则

建议的告警规则：
- 5xx错误率超过1%
- 平均响应时间超过1秒
- 慢请求数量异常
- 特定路径错误率异常

### 3. 日志分析

可以使用ELK、Grafana等工具分析日志：
- 按时间段统计请求量
- 分析热点API
- 监控用户行为
- 性能瓶颈分析

## 扩展功能

### 1. 自定义过滤器

```go
// 可以添加路径过滤器
func shouldLogPath(path string) bool {
    skipPaths := []string{"/health", "/metrics", "/favicon.ico"}
    for _, skipPath := range skipPaths {
        if path == skipPath {
            return false
        }
    }
    return true
}
```

### 2. 业务指标记录

```go
// 在业务处理中添加指标
c.Set("business_metrics", map[string]interface{}{
    "orders_processed": 5,
    "revenue_generated": 299.99,
    "cache_hit_rate": 0.85,
})
```

### 3. 链路追踪集成

```go
// 集成分布式链路追踪
import "go.opentelemetry.io/otel/trace"

// 在中间件中添加trace信息
if span := trace.SpanFromContext(c.Request.Context()); span.IsRecording() {
    requestInfo["trace_id"] = span.SpanContext().TraceID().String()
    requestInfo["span_id"] = span.SpanContext().SpanID().String()
}
```

通过这个详细的请求日志中间件，你可以获得完整的请求生命周期可见性，帮助快速定位问题、监控性能和分析用户行为。
