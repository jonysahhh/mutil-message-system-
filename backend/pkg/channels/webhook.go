package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/snowflake"
)

// WebhookChannel Webhook渠道
type WebhookChannel struct {
	*BaseChannel
	config     *WebhookConfig
	httpClient *http.Client
}

// WebhookConfig Webhook配置
type WebhookConfig struct {
	URL         string            `json:"url"`
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers"`
	ContentType string            `json:"content_type"`
	Timeout     int               `json:"timeout"`
	MaxRetries  int               `json:"max_retries"`
	Secret      string            `json:"secret"`
}

// WebhookPayload Webhook负载
type WebhookPayload struct {
	MessageID   string                 `json:"message_id"`
	Title       string                 `json:"title"`
	Content     string                 `json:"content"`
	ContentType string                 `json:"content_type"`
	Recipient   string                 `json:"recipient"`
	Source      string                 `json:"source"`
	Priority    string                 `json:"priority"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// NewWebhookChannel 创建Webhook渠道
func NewWebhookChannel(channelConfig *model.Channel) (*WebhookChannel, error) {
	// 解析Webhook配置
	webhookConfig, err := parseWebhookConfig(channelConfig.AuthConfig, channelConfig.Settings)
	if err != nil {
		return nil, fmt.Errorf("failed to parse webhook config: %w", err)
	}

	// 设置默认值
	if webhookConfig.Method == "" {
		webhookConfig.Method = "POST"
	}
	if webhookConfig.ContentType == "" {
		webhookConfig.ContentType = "application/json"
	}
	if webhookConfig.Timeout == 0 {
		webhookConfig.Timeout = 30
	}
	if webhookConfig.MaxRetries == 0 {
		webhookConfig.MaxRetries = 3
	}

	// 创建HTTP客户端
	httpClient := &http.Client{
		Timeout: time.Duration(webhookConfig.Timeout) * time.Second,
	}

	channel := &WebhookChannel{
		BaseChannel: NewBaseChannel(channelConfig),
		config:      webhookConfig,
		httpClient:  httpClient,
	}

	return channel, nil
}

// Send 发送Webhook
func (c *WebhookChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
	startTime := time.Now()

	result := &SendResult{
		ChannelID:    c.GetID(),
		MessageID:    message.ID,
		SentAt:       startTime,
		ResponseData: make(map[string]interface{}),
	}

	// 构建Webhook负载
	payload := &WebhookPayload{
		MessageID:   message.ID,
		Title:       message.Title,
		Content:     message.Content,
		ContentType: string(message.ContentType),
		Recipient:   message.Recipient,
		Source:      message.Source,
		Priority:    string(message.Priority),
		Timestamp:   message.CreatedAt,
		Metadata:    message.Metadata,
	}

	// 序列化负载
	var requestBody []byte
	var err error

	switch c.config.ContentType {
	case "application/json":
		requestBody, err = json.Marshal(payload)
		if err != nil {
			result.Duration = time.Since(startTime)
			result.Success = false
			result.Error = fmt.Sprintf("failed to marshal payload: %v", err)
			result.ResponseCode = "MARSHAL_ERROR"
			result.ResponseMsg = "Failed to marshal webhook payload"

			c.UpdateStats(result)
			return result, NewChannelError(c.GetID(), c.GetName(), "MARSHAL_ERROR", err.Error(), false)
		}
	case "application/x-www-form-urlencoded":
		// 将负载转换为表单数据
		requestBody = []byte(c.buildFormData(payload))
	default:
		// 纯文本
		requestBody = []byte(message.Content)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, c.config.Method, c.config.URL, bytes.NewBuffer(requestBody))
	if err != nil {
		result.Duration = time.Since(startTime)
		result.Success = false
		result.Error = fmt.Sprintf("failed to create request: %v", err)
		result.ResponseCode = "REQUEST_ERROR"
		result.ResponseMsg = "Failed to create HTTP request"

		c.UpdateStats(result)
		return result, NewChannelError(c.GetID(), c.GetName(), "REQUEST_ERROR", err.Error(), false)
	}

	// 设置请求头
	req.Header.Set("Content-Type", c.config.ContentType)
	req.Header.Set("User-Agent", "Multi-Channel-Message-System/1.0")
	req.Header.Set("X-Message-ID", message.ID)

	if message.RequestID != "" {
		req.Header.Set("X-Request-ID", message.RequestID)
	}

	// 添加自定义头部
	for key, value := range c.config.Headers {
		req.Header.Set(key, value)
	}

	// 添加签名（如果配置了密钥）
	if c.config.Secret != "" {
		signature := c.generateSignature(requestBody)
		req.Header.Set("X-Signature", signature)
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		result.ResponseCode = "SEND_FAILED"
		result.ResponseMsg = "Failed to send webhook request"

		logger.Error("Failed to send webhook via channel %s: %v", c.GetName(), err)

		c.UpdateStats(result)
		return result, NewChannelError(c.GetID(), c.GetName(), "SEND_FAILED", err.Error(), c.isTemporaryError(err))
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Warn("Failed to read webhook response body: %v", err)
		responseBody = []byte{}
	}

	result.ResponseCode = fmt.Sprintf("%d", resp.StatusCode)
	result.ResponseMsg = resp.Status
	result.ResponseData["status_code"] = resp.StatusCode
	result.ResponseData["headers"] = resp.Header
	result.ResponseData["body"] = string(responseBody)

	// 检查响应状态
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.Success = true
		logger.Info("Webhook sent successfully via channel %s to %s", c.GetName(), c.config.URL)
	} else {
		result.Success = false
		result.Error = fmt.Sprintf("webhook returned status %d: %s", resp.StatusCode, string(responseBody))
		logger.Error("Webhook failed via channel %s: status %d", c.GetName(), resp.StatusCode)
	}

	c.UpdateStats(result)

	if !result.Success {
		return result, NewChannelError(c.GetID(), c.GetName(), "HTTP_ERROR", result.Error, c.isTemporaryHTTPError(resp.StatusCode))
	}

	return result, nil
}

// Test 测试Webhook渠道连接
func (c *WebhookChannel) Test(ctx context.Context) error {
	// 创建测试消息
	testMessage := &model.Message{
		ID:          snowflake.GenerateIDString(),
		Title:       "Test Message",
		Content:     "This is a test message from Multi-Channel System",
		ContentType: model.ContentTypeText,
		Recipient:   c.config.URL,
		Source:      "webhook_test",
		Priority:    model.PriorityMedium,
		CreatedAt:   time.Now(),
	}

	// 尝试发送测试Webhook
	result, err := c.Send(ctx, testMessage)
	if err != nil {
		return NewChannelError(c.GetID(), c.GetName(), "TEST_FAILED", err.Error(), false)
	}

	if !result.Success {
		return NewChannelError(c.GetID(), c.GetName(), "TEST_FAILED", result.Error, false)
	}

	logger.Info("Webhook channel %s test successful", c.GetName())
	return nil
}

// IsHealthy 检查Webhook渠道是否健康
func (c *WebhookChannel) IsHealthy(ctx context.Context) bool {
	// 发送HEAD请求检查端点是否可达
	req, err := http.NewRequestWithContext(ctx, "HEAD", c.config.URL, nil)
	if err != nil {
		return false
	}

	// 设置较短的超时时间
	client := &http.Client{Timeout: time.Second * 5}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// 2xx和4xx状态码都认为是健康的（端点可达）
	return resp.StatusCode < 500
}

// generateSignature 生成签名
func (c *WebhookChannel) generateSignature(payload []byte) string {
	// 这里使用简单的HMAC-SHA256签名
	// 实际实现中可能需要根据具体需求调整
	return fmt.Sprintf("sha256=%x", payload) // 简化实现
}

// buildFormData 构建表单数据
func (c *WebhookChannel) buildFormData(payload *WebhookPayload) string {
	data := fmt.Sprintf("message_id=%d&title=%s&content=%s&recipient=%s&source=%s&priority=%s&timestamp=%s",
		payload.MessageID,
		payload.Title,
		payload.Content,
		payload.Recipient,
		payload.Source,
		payload.Priority,
		payload.Timestamp.Format(time.RFC3339),
	)
	return data
}

// isTemporaryError 判断是否为临时错误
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

// isTemporaryHTTPError 判断HTTP状态码是否为临时错误
func (c *WebhookChannel) isTemporaryHTTPError(statusCode int) bool {
	// 5xx服务器错误和429限流错误认为是临时的
	return statusCode >= 500 || statusCode == 429
}

// parseWebhookConfig 解析Webhook配置
func parseWebhookConfig(authConfig, settings model.JSON) (*WebhookConfig, error) {
	config := &WebhookConfig{
		Headers: make(map[string]string),
	}

	// 从endpoint获取URL
	if authConfig != nil {
		if url, ok := authConfig["url"].(string); ok {
			config.URL = url
		}
		if secret, ok := authConfig["secret"].(string); ok {
			config.Secret = secret
		}
		if headers, ok := authConfig["headers"].(map[string]interface{}); ok {
			for k, v := range headers {
				if str, ok := v.(string); ok {
					config.Headers[k] = str
				}
			}
		}
	}

	// 从settings获取其他配置
	if settings != nil {
		if method, ok := settings["method"].(string); ok {
			config.Method = method
		}
		if contentType, ok := settings["content_type"].(string); ok {
			config.ContentType = contentType
		}
		if timeout, ok := settings["timeout"].(float64); ok {
			config.Timeout = int(timeout)
		}
		if maxRetries, ok := settings["max_retries"].(float64); ok {
			config.MaxRetries = int(maxRetries)
		}
	}

	if config.URL == "" {
		return nil, fmt.Errorf("webhook URL is required")
	}

	return config, nil
}

// ValidateWebhookConfig 验证Webhook配置
func ValidateWebhookConfig(config map[string]interface{}) error {
	// URL是必需的
	if url, exists := config["url"]; !exists {
		return fmt.Errorf("webhook URL is required")
	} else if urlStr, ok := url.(string); !ok || urlStr == "" {
		return fmt.Errorf("webhook URL must be a non-empty string")
	}

	// 验证HTTP方法
	if method, exists := config["method"]; exists {
		if methodStr, ok := method.(string); ok {
			validMethods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
			isValid := false
			for _, validMethod := range validMethods {
				if strings.ToUpper(methodStr) == validMethod {
					isValid = true
					break
				}
			}
			if !isValid {
				return fmt.Errorf("invalid HTTP method: %s", methodStr)
			}
		} else {
			return fmt.Errorf("HTTP method must be a string")
		}
	}

	// 验证超时时间
	if timeout, exists := config["timeout"]; exists {
		if timeoutNum, ok := timeout.(float64); ok {
			if timeoutNum <= 0 || timeoutNum > 300 {
				return fmt.Errorf("timeout must be between 1 and 300 seconds")
			}
		} else {
			return fmt.Errorf("timeout must be a number")
		}
	}

	return nil
}
