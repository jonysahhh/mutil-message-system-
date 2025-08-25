# 渠道实现技术细节

## 1. 邮件渠道 (email.go)

### 技术架构

邮件渠道基于SMTP协议实现，使用`gopkg.in/gomail.v2`库进行邮件发送。

#### 核心组件

```go
type EmailChannel struct {
    *BaseChannel                    // 基础渠道功能
    dialer *gomail.Dialer          // SMTP连接器
    config *EmailConfig            // 邮件配置
}

type EmailConfig struct {
    Host     string `json:"host"`     // SMTP服务器地址
    Port     int    `json:"port"`     // SMTP端口
    Username string `json:"username"` // 用户名
    Password string `json:"password"` // 密码/应用专用密码
    From     string `json:"from"`     // 发件人地址
    UseTLS   bool   `json:"use_tls"`  // 是否使用TLS
    UseSSL   bool   `json:"use_ssl"`  // 是否使用SSL
}
```

#### 发送流程

1. **消息构建**: 创建gomail.Message对象
2. **头部设置**: 设置发件人、收件人、主题等
3. **内容设置**: 支持HTML和纯文本格式
4. **自定义头部**: 添加消息ID、来源等追踪信息
5. **SMTP发送**: 通过DialAndSend方法发送
6. **结果处理**: 记录发送时间、状态和错误信息

#### 特性详解

**多收件人支持**
```go
recipients := strings.Split(message.Recipient, ",")
for i, recipient := range recipients {
    recipients[i] = strings.TrimSpace(recipient)
}
m.SetHeader("To", recipients...)
```

**内容类型处理**
```go
if message.ContentType == model.ContentTypeHTML {
    m.SetBody("text/html", message.Content)
} else {
    m.SetBody("text/plain", message.Content)
}
```

**错误分类**
- 临时错误: 网络超时、连接拒绝、服务不可用
- 永久错误: 认证失败、邮箱不存在、格式错误

#### 健康检查

使用简单的SMTP连接测试：
```go
func (c *EmailChannel) IsHealthy(ctx context.Context) bool {
    conn, err := smtp.Dial(fmt.Sprintf("%s:%d", c.config.Host, c.config.Port))
    if err != nil {
        return false
    }
    defer conn.Close()
    return true
}
```

### 配置最佳实践

#### Gmail配置
```json
{
  "host": "smtp.gmail.com",
  "port": 587,
  "username": "your-email@gmail.com",
  "password": "app-specific-password",
  "from": "noreply@yourcompany.com",
  "use_tls": true,
  "use_ssl": false
}
```

#### Outlook配置
```json
{
  "host": "smtp-mail.outlook.com",
  "port": 587,
  "username": "your-email@outlook.com",
  "password": "your-password",
  "from": "your-email@outlook.com",
  "use_tls": true,
  "use_ssl": false
}
```

#### 企业邮箱配置
```json
{
  "host": "smtp.exmail.qq.com",
  "port": 465,
  "username": "your-email@yourcompany.com",
  "password": "your-password",
  "from": "noreply@yourcompany.com",
  "use_tls": false,
  "use_ssl": true
}
```

## 2. 短信渠道 (sms.go)

### 技术架构

短信渠道支持多个服务商，通过统一接口适配不同的API。

#### 核心组件

```go
type SMSChannel struct {
    *BaseChannel
    config     *SMSConfig      // 短信配置
    httpClient *http.Client    // HTTP客户端
}

type SMSConfig struct {
    Provider  string `json:"provider"`   // 服务商
    AccessKey string `json:"access_key"` // 访问密钥
    SecretKey string `json:"secret_key"` // 密钥
    Region    string `json:"region"`     // 区域
    SignName  string `json:"sign_name"`  // 签名
    Endpoint  string `json:"endpoint"`   // API端点
}
```

#### 支持的服务商

**阿里云短信**
- API版本: 2017-05-25
- 认证方式: HMAC-SHA1签名
- 支持功能: 单发、群发、模板短信

**腾讯云短信**
- API版本: 2021-01-11
- 认证方式: TC3-HMAC-SHA256
- 支持功能: 单发、群发、模板短信

#### 发送流程

1. **参数构建**: 根据服务商构建请求参数
2. **签名生成**: 使用对应算法生成请求签名
3. **HTTP请求**: 发送POST/GET请求到API端点
4. **响应解析**: 解析JSON响应获取结果
5. **状态映射**: 将服务商状态码映射为统一状态

#### 阿里云实现细节

**签名算法**
```go
func (c *SMSChannel) generateAliyunSignature(params map[string]string) string {
    // 1. 排序参数
    var keys []string
    for k := range params {
        if k != "Signature" {
            keys = append(keys, k)
        }
    }
    sort.Strings(keys)
    
    // 2. 构建签名字符串
    var signStr strings.Builder
    signStr.WriteString("GET&%2F&")
    
    // 3. URL编码参数
    var paramStr strings.Builder
    for i, k := range keys {
        if i > 0 {
            paramStr.WriteString("&")
        }
        paramStr.WriteString(url.QueryEscape(k))
        paramStr.WriteString("=")
        paramStr.WriteString(url.QueryEscape(params[k]))
    }
    
    signStr.WriteString(url.QueryEscape(paramStr.String()))
    
    // 4. HMAC-SHA1计算
    mac := hmac.New(sha256.New, []byte(c.config.SecretKey+"&"))
    mac.Write([]byte(signStr.String()))
    return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
```

**请求参数**
```go
params := map[string]string{
    "Action":           "SendSms",
    "Version":          "2017-05-25",
    "RegionId":         c.config.Region,
    "PhoneNumbers":     message.Recipient,
    "SignName":         c.config.SignName,
    "TemplateCode":     "SMS_123456789",
    "TemplateParam":    message.Content,
    "Format":           "JSON",
    "Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
    "SignatureMethod":  "HMAC-SHA1",
    "SignatureVersion": "1.0",
    "SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
    "AccessKeyId":      c.config.AccessKey,
}
```

#### 腾讯云实现细节

**请求体构建**
```go
requestBody := map[string]interface{}{
    "PhoneNumberSet":   []string{message.Recipient},
    "SmsSdkAppId":      "your_app_id",
    "SignName":         c.config.SignName,
    "TemplateId":       "template_id",
    "TemplateParamSet": []string{message.Content},
}
```

### 错误处理

#### 常见错误码映射

**阿里云错误码**
- `OK`: 发送成功
- `InvalidPhoneNumbers`: 手机号格式错误
- `SignatureDoesNotMatch`: 签名验证失败
- `Throttling`: 请求频率过高

**腾讯云错误码**
- `Success`: 发送成功
- `InvalidParameter`: 参数错误
- `UnauthorizedOperation`: 未授权操作
- `RequestLimitExceeded`: 请求频率限制

## 3. Webhook渠道 (webhook.go)

### 技术架构

Webhook渠道通过HTTP/HTTPS协议向指定URL发送消息数据。

#### 核心组件

```go
type WebhookChannel struct {
    *BaseChannel
    config     *WebhookConfig  // Webhook配置
    httpClient *http.Client    // HTTP客户端
}

type WebhookConfig struct {
    URL         string            `json:"url"`          // 目标URL
    Method      string            `json:"method"`       // HTTP方法
    Headers     map[string]string `json:"headers"`      // 自定义头部
    ContentType string            `json:"content_type"` // 内容类型
    Timeout     int               `json:"timeout"`      // 超时时间
    MaxRetries  int               `json:"max_retries"`  // 最大重试次数
    Secret      string            `json:"secret"`       // 签名密钥
}

type WebhookPayload struct {
    MessageID   int64                  `json:"message_id"`
    Title       string                 `json:"title"`
    Content     string                 `json:"content"`
    ContentType string                 `json:"content_type"`
    Recipient   string                 `json:"recipient"`
    Source      string                 `json:"source"`
    Priority    string                 `json:"priority"`
    Timestamp   time.Time              `json:"timestamp"`
    Metadata    map[string]interface{} `json:"metadata,omitempty"`
}
```

#### 发送流程

1. **负载构建**: 创建WebhookPayload结构
2. **序列化**: 根据ContentType序列化数据
3. **请求创建**: 创建HTTP请求对象
4. **头部设置**: 添加自定义头部和系统头部
5. **签名生成**: 如果配置了密钥则生成签名
6. **请求发送**: 执行HTTP请求
7. **响应处理**: 解析响应状态和内容

#### 内容类型支持

**JSON格式**
```go
case "application/json":
    requestBody, err = json.Marshal(payload)
```

**表单格式**
```go
case "application/x-www-form-urlencoded":
    requestBody = []byte(c.buildFormData(payload))
```

**纯文本格式**
```go
default:
    requestBody = []byte(message.Content)
```

#### 签名机制

```go
func (c *WebhookChannel) generateSignature(payload []byte) string {
    // 简化实现，实际应使用HMAC-SHA256
    return fmt.Sprintf("sha256=%x", payload)
}
```

#### 健康检查

使用HEAD请求检查端点可达性：
```go
func (c *WebhookChannel) IsHealthy(ctx context.Context) bool {
    req, err := http.NewRequestWithContext(ctx, "HEAD", c.config.URL, nil)
    if err != nil {
        return false
    }
    
    client := &http.Client{Timeout: time.Second * 5}
    resp, err := client.Do(req)
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    
    // 2xx和4xx状态码都认为是健康的（端点可达）
    return resp.StatusCode < 500
}
```

### 错误分类

#### HTTP状态码处理

**成功状态 (2xx)**
- 200-299: 请求成功

**客户端错误 (4xx)**
- 400: 请求格式错误（永久错误）
- 401: 认证失败（永久错误）
- 404: 端点不存在（永久错误）
- 429: 请求频率限制（临时错误）

**服务器错误 (5xx)**
- 500-599: 服务器错误（临时错误）

#### 网络错误处理

```go
func (c *WebhookChannel) isTemporaryError(err error) bool {
    errStr := strings.ToLower(err.Error())
    
    temporaryKeywords := []string{
        "timeout",
        "connection refused",
        "network unreachable",
        "temporary failure",
        "service unavailable",
        "too many requests",
    }
    
    for _, keyword := range temporaryKeywords {
        if strings.Contains(errStr, keyword) {
            return true
        }
    }
    
    return false
}
```

## 性能优化

### 连接池配置

```go
// HTTP客户端优化
httpClient := &http.Client{
    Timeout: time.Duration(config.Timeout) * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
        DisableKeepAlives:   false,
    },
}
```

### 并发控制

每个渠道支持配置最大并发数：
```go
type Channel struct {
    MaxConcurrency int `json:"max_concurrency"`
    // ...
}
```

### 缓存策略

- 渠道配置缓存
- 连接池复用
- 统计信息缓存

## 监控指标

### 关键指标

1. **发送成功率**: `success_count / total_sent * 100`
2. **平均延迟**: `sum(duration) / total_sent`
3. **错误率**: `failed_count / total_sent * 100`
4. **吞吐量**: `total_sent / time_window`

### 告警规则

1. 成功率低于95%
2. 平均延迟超过5秒
3. 连续失败超过10次
4. 渠道健康检查失败

## 扩展开发

### 添加新服务商（短信）

1. **实现发送方法**
```go
func (c *SMSChannel) sendNewProviderSMS(ctx context.Context, message *model.Message, result *SendResult) error {
    // 实现新服务商的API调用
}
```

2. **添加到发送逻辑**
```go
switch c.config.Provider {
case "new_provider":
    err = c.sendNewProviderSMS(ctx, message, result)
}
```

3. **添加配置验证**
```go
func ValidateSMSConfig(config map[string]interface{}) error {
    if provider == "new_provider" {
        // 验证新服务商特定配置
    }
}
```

### 自定义Webhook格式

```go
type CustomWebhookPayload struct {
    Event     string                 `json:"event"`
    Data      interface{}            `json:"data"`
    Timestamp int64                  `json:"timestamp"`
    Signature string                 `json:"signature"`
}
```

通过这些详细的技术说明，开发者可以深入了解每个渠道的实现细节，并根据需要进行定制和扩展。
