package channels

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/snowflake"
)

// SMSChannel 短信渠道
type SMSChannel struct {
	*BaseChannel
	config     *SMSConfig
	httpClient *http.Client
}

// SMSConfig 短信配置
type SMSConfig struct {
	Provider  string `json:"provider"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
	SignName  string `json:"sign_name"`
	Endpoint  string `json:"endpoint"`
}

// SMSRequest 短信请求
type SMSRequest struct {
	PhoneNumbers  string `json:"phone_numbers"`
	SignName      string `json:"sign_name"`
	TemplateCode  string `json:"template_code"`
	TemplateParam string `json:"template_param"`
}

// SMSResponse 短信响应
type SMSResponse struct {
	RequestID string `json:"request_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	BizID     string `json:"biz_id"`
}

// NewSMSChannel 创建短信渠道
func NewSMSChannel(channelConfig *model.Channel) (*SMSChannel, error) {
	// 解析短信配置
	smsConfig, err := parseSMSConfig(channelConfig.AuthConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SMS config: %w", err)
	}
	if smsConfig.Endpoint == "" {
		smsConfig.Endpoint = channelConfig.Endpoint
	}

	// 设置默认端点
	if smsConfig.Endpoint == "" {
		switch smsConfig.Provider {
		case "aliyun":
			smsConfig.Endpoint = "https://dysmsapi.aliyuncs.com"
		case "tencent":
			smsConfig.Endpoint = "https://sms.tencentcloudapi.com"
		default:
			return nil, fmt.Errorf("unsupported SMS provider: %s", smsConfig.Provider)
		}
	}

	channel := &SMSChannel{
		BaseChannel: NewBaseChannel(channelConfig),
		config:      smsConfig,
		httpClient: &http.Client{
			Timeout: time.Duration(channelConfig.Timeout) * time.Second,
		},
	}

	return channel, nil
}

// Send 发送短信
func (c *SMSChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
	startTime := time.Now()

	result := &SendResult{
		ChannelID:    c.GetID(),
		MessageID:    message.ID,
		SentAt:       startTime,
		ResponseData: make(map[string]interface{}),
	}

	var err error
	switch c.config.Provider {
	case "aliyun":
		err = c.sendAliyunSMS(ctx, message, result)
	case "tencent":
		err = c.sendTencentSMS(ctx, message, result)
	default:
		err = fmt.Errorf("unsupported SMS provider: %s", c.config.Provider)
	}

	result.Duration = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		if result.ResponseCode == "" {
			result.ResponseCode = "SEND_FAILED"
		}
		if result.ResponseMsg == "" {
			result.ResponseMsg = "Failed to send SMS"
		}

		logger.Error("Failed to send SMS via channel %s: %v", c.GetName(), err)

		// 更新统计信息
		c.UpdateStats(result)

		return result, NewChannelError(c.GetID(), c.GetName(), "SEND_FAILED", err.Error(), c.isTemporaryError(err))
	}

	result.Success = true
	if result.ResponseCode == "" {
		result.ResponseCode = "SENT"
	}
	if result.ResponseMsg == "" {
		result.ResponseMsg = "SMS sent successfully"
	}

	logger.Info("SMS sent successfully via channel %s to %s", c.GetName(), message.Recipient)

	// 更新统计信息
	c.UpdateStats(result)

	return result, nil
}

// sendAliyunSMS 发送阿里云短信
func (c *SMSChannel) sendAliyunSMS(ctx context.Context, message *model.Message, result *SendResult) error {
	// 构建请求参数
	params := map[string]string{
		"Action":           "SendSms",
		"Version":          "2017-05-25",
		"RegionId":         c.config.Region,
		"PhoneNumbers":     message.Recipient,
		"SignName":         c.config.SignName,
		"TemplateCode":     "SMS_123456789", // 这里应该从消息或配置中获取
		"TemplateParam":    message.Content,
		"Format":           "JSON",
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
		"AccessKeyId":      c.config.AccessKey,
	}

	// 生成签名
	signature := c.generateAliyunSignature(params)
	params["Signature"] = signature

	// 构建请求URL
	reqURL := c.config.Endpoint + "/?" + c.buildQueryString(params)

	// 发送请求
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var smsResp SMSResponse
	if err := json.Unmarshal(body, &smsResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	result.ResponseCode = smsResp.Code
	result.ResponseMsg = smsResp.Message
	result.ResponseData["request_id"] = smsResp.RequestID
	result.ResponseData["biz_id"] = smsResp.BizID

	if smsResp.Code != "OK" {
		return fmt.Errorf("SMS send failed: %s - %s", smsResp.Code, smsResp.Message)
	}

	return nil
}

// sendTencentSMS 发送腾讯云短信
func (c *SMSChannel) sendTencentSMS(ctx context.Context, message *model.Message, result *SendResult) error {
	// 腾讯云短信API实现
	// 这里简化实现，实际应该使用腾讯云SDK

	requestBody := map[string]interface{}{
		"PhoneNumberSet":   []string{message.Recipient},
		"SmsSdkAppId":      "your_app_id",
		"SignName":         c.config.SignName,
		"TemplateId":       "template_id",
		"TemplateParamSet": []string{message.Content},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.Endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.generateTencentAuth())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	result.ResponseData = response

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("SMS send failed with status: %d", resp.StatusCode)
	}

	return nil
}

// Test 测试短信渠道连接
func (c *SMSChannel) Test(ctx context.Context) error {
	// 创建测试消息
	testMessage := &model.Message{
		ID:        snowflake.GenerateIDString(),
		Content:   "Test message from Multi-Channel System",
		Recipient: c.config.AccessKey, // 使用配置的手机号进行测试
	}

	// 尝试发送测试短信
	_, err := c.Send(ctx, testMessage)
	if err != nil {
		return NewChannelError(c.GetID(), c.GetName(), "TEST_FAILED", err.Error(), c.isTemporaryError(err))
	}

	logger.Info("SMS channel %s test successful", c.GetName())
	return nil
}

// IsHealthy 检查短信渠道是否健康
func (c *SMSChannel) IsHealthy(ctx context.Context) bool {
	// 简单的连接测试
	req, err := http.NewRequestWithContext(ctx, "HEAD", c.config.Endpoint, nil)
	if err != nil {
		return false
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode < 500
}

// generateAliyunSignature 生成阿里云签名
func (c *SMSChannel) generateAliyunSignature(params map[string]string) string {
	// 排序参数
	var keys []string
	for k := range params {
		if k != "Signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 构建签名字符串
	var signStr strings.Builder
	signStr.WriteString("GET&%2F&")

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

	// 计算HMAC-SHA1
	mac := hmac.New(sha256.New, []byte(c.config.SecretKey+"&"))
	mac.Write([]byte(signStr.String()))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// generateTencentAuth 生成腾讯云认证
func (c *SMSChannel) generateTencentAuth() string {
	// 腾讯云认证实现
	//TODO 这里简化实现，实际应该按照腾讯云API规范生成
	return "Bearer " + c.config.AccessKey
}

// buildQueryString 构建查询字符串
func (c *SMSChannel) buildQueryString(params map[string]string) string {
	var parts []string
	for k, v := range params {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	return strings.Join(parts, "&")
}

// isTemporaryError 判断是否为临时错误
func (c *SMSChannel) isTemporaryError(err error) bool {
	errStr := strings.ToLower(err.Error())

	temporaryKeywords := []string{
		"timeout",
		"connection refused",
		"network unreachable",
		"temporary failure",
		"service unavailable",
		"rate limit",
		"throttling",
	}

	for _, keyword := range temporaryKeywords {
		if strings.Contains(errStr, keyword) {
			return true
		}
	}

	return false
}

// parseSMSConfig 解析短信配置
func parseSMSConfig(authConfig model.JSON) (*SMSConfig, error) {
	config := &SMSConfig{
		Region: "cn-hangzhou", // 默认区域
	}

	if authConfig == nil {
		return nil, fmt.Errorf("SMS auth config is required")
	}

	if provider, ok := authConfig["provider"].(string); ok {
		config.Provider = provider
	} else {
		return nil, fmt.Errorf("SMS provider is required")
	}

	if accessKey, ok := authConfig["access_key"].(string); ok {
		config.AccessKey = accessKey
	} else {
		return nil, fmt.Errorf("SMS access key is required")
	}

	if secretKey, ok := authConfig["secret_key"].(string); ok {
		config.SecretKey = secretKey
	} else {
		return nil, fmt.Errorf("SMS secret key is required")
	}

	if region, ok := authConfig["region"].(string); ok {
		config.Region = region
	}

	if signName, ok := authConfig["sign_name"].(string); ok {
		config.SignName = signName
	}

	if endpoint, ok := authConfig["endpoint"].(string); ok {
		config.Endpoint = endpoint
	}

	return config, nil
}

// ValidateSMSConfig 验证短信配置
func ValidateSMSConfig(config map[string]interface{}) error {
	requiredFields := []string{"provider", "access_key", "secret_key"}

	for _, field := range requiredFields {
		if _, exists := config[field]; !exists {
			return fmt.Errorf("SMS config field '%s' is required", field)
		}

		if str, ok := config[field].(string); !ok || str == "" {
			return fmt.Errorf("SMS config field '%s' must be a non-empty string", field)
		}
	}

	// 验证提供商
	provider, _ := config["provider"].(string)
	supportedProviders := []string{"aliyun", "tencent"}
	isSupported := false
	for _, p := range supportedProviders {
		if p == provider {
			isSupported = true
			break
		}
	}

	if !isSupported {
		return fmt.Errorf("unsupported SMS provider: %s, supported providers: %v", provider, supportedProviders)
	}

	return nil
}
