package channels

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"gopkg.in/gomail.v2"
)

// EmailChannel 邮件渠道
type EmailChannel struct {
	*BaseChannel
	dialer *gomail.Dialer
	config *EmailConfig
}

// EmailConfig 邮件配置
type EmailConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	UseTLS   bool   `json:"use_tls"`
	UseSSL   bool   `json:"use_ssl"`
}

// NewEmailChannel 创建邮件渠道
func NewEmailChannel(channelConfig *model.Channel) (*EmailChannel, error) {
	// 解析邮件配置
	emailConfig, err := parseEmailConfig(channelConfig.AuthConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse email config: %w", err)
	}

	// 创建邮件发送器
	dialer := gomail.NewDialer(emailConfig.Host, emailConfig.Port, emailConfig.Username, emailConfig.Password)

	// 设置TLS配置
	if emailConfig.UseTLS {
		dialer.TLSConfig = nil // 使用默认TLS配置
	}

	if emailConfig.UseSSL {
		dialer.SSL = true
	}

	channel := &EmailChannel{
		BaseChannel: NewBaseChannel(channelConfig),
		dialer:      dialer,
		config:      emailConfig,
	}

	return channel, nil
}

// Send 发送邮件
func (c *EmailChannel) Send(ctx context.Context, message *model.Message) (*SendResult, error) {
	startTime := time.Now()

	result := &SendResult{
		ChannelID:    c.GetID(),
		MessageID:    message.ID,
		SentAt:       startTime,
		ResponseData: make(map[string]interface{}),
	}

	// 创建邮件消息
	m := gomail.NewMessage()

	// 设置发件人
	from := c.config.From
	if from == "" {
		from = c.config.Username
	}
	m.SetHeader("From", from)

	// 设置收件人
	recipients := strings.Split(message.Recipient, ",")
	for i, recipient := range recipients {
		recipients[i] = strings.TrimSpace(recipient)
	}
	m.SetHeader("To", recipients...)

	// 设置主题
	subject := message.Title
	if subject == "" {
		subject = "Message from Multi-Channel System"
	}
	m.SetHeader("Subject", subject)

	// 设置邮件内容
	if message.ContentType == model.ContentTypeHTML {
		m.SetBody("text/html", message.Content)
	} else {
		m.SetBody("text/plain", message.Content)
	}

	// 添加自定义头部
	m.SetHeader("X-Message-ID", message.ID)
	m.SetHeader("X-Source", message.Source)
	if message.RequestID != "" {
		m.SetHeader("X-Request-ID", message.RequestID)
	}

	// 发送邮件
	err := c.dialer.DialAndSend(m)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		result.ResponseCode = "SEND_FAILED"
		result.ResponseMsg = "Failed to send email"

		logger.Error("Failed to send email via channel %s: %v", c.GetName(), err)

		// 更新统计信息
		c.UpdateStats(result)

		return result, NewChannelError(c.GetID(), c.GetName(), "SEND_FAILED", err.Error(), c.isTemporaryError(err))
	}

	result.Success = true
	result.ResponseCode = "SENT"
	result.ResponseMsg = "Email sent successfully"
	result.ResponseData["recipients"] = recipients
	result.ResponseData["subject"] = subject

	logger.Info("Email sent successfully via channel %s to %s", c.GetName(), message.Recipient)

	// 更新统计信息
	c.UpdateStats(result)

	return result, nil
}

// Test 测试邮件渠道连接
func (c *EmailChannel) Test(ctx context.Context) error {
	// 创建测试邮件
	m := gomail.NewMessage()
	m.SetHeader("From", c.config.From)
	m.SetHeader("To", c.config.From) // 发送给自己
	m.SetHeader("Subject", "Test Email from Multi-Channel System")
	m.SetBody("text/plain", "This is a test email to verify the email channel configuration.")

	// 尝试发送
	err := c.dialer.DialAndSend(m)
	if err != nil {
		return NewChannelError(c.GetID(), c.GetName(), "TEST_FAILED", err.Error(), c.isTemporaryError(err))
	}

	logger.Info("Email channel %s test successful", c.GetName())
	return nil
}

// IsHealthy 检查邮件渠道是否健康
func (c *EmailChannel) IsHealthy(ctx context.Context) bool {
	// 简单的连接测试
	// TLS配置
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         c.config.Host,
	}
	// 连接服务器
	addr := fmt.Sprintf("%s:%d", c.config.Host, c.config.Port)
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}

// isTemporaryError 判断是否为临时错误
func (c *EmailChannel) isTemporaryError(err error) bool {
	errStr := strings.ToLower(err.Error())

	// 网络相关错误通常是临时的
	temporaryKeywords := []string{
		"timeout",
		"connection refused",
		"network unreachable",
		"temporary failure",
		"service unavailable",
		"too many connections",
		"rate limit",
	}

	for _, keyword := range temporaryKeywords {
		if strings.Contains(errStr, keyword) {
			return true
		}
	}

	return false
}

// parseEmailConfig 解析邮件配置
func parseEmailConfig(authConfig model.JSON) (*EmailConfig, error) {
	config := &EmailConfig{
		Port:   587, // 默认端口
		UseTLS: true,
	}

	if authConfig == nil {
		return nil, fmt.Errorf("email auth config is required")
	}

	if host, ok := authConfig["host"].(string); ok {
		config.Host = host
	} else {
		return nil, fmt.Errorf("email host is required")
	}

	if port, ok := authConfig["port"].(float64); ok {
		config.Port = int(port)
	}

	if username, ok := authConfig["username"].(string); ok {
		config.Username = username
	} else {
		return nil, fmt.Errorf("email username is required")
	}

	if password, ok := authConfig["password"].(string); ok {
		config.Password = password
	} else {
		return nil, fmt.Errorf("email password is required")
	}

	if from, ok := authConfig["from"].(string); ok {
		config.From = from
	}

	if useTLS, ok := authConfig["use_tls"].(bool); ok {
		config.UseTLS = useTLS
	}

	if useSSL, ok := authConfig["use_ssl"].(bool); ok {
		config.UseSSL = useSSL
	}

	return config, nil
}

// ValidateEmailConfig 验证邮件配置
func ValidateEmailConfig(config map[string]interface{}) error {
	requiredFields := []string{"host", "username", "password"}

	for _, field := range requiredFields {
		if _, exists := config[field]; !exists {
			return fmt.Errorf("email config field '%s' is required", field)
		}

		if str, ok := config[field].(string); !ok || str == "" {
			return fmt.Errorf("email config field '%s' must be a non-empty string", field)
		}
	}

	// 验证端口
	if port, exists := config["port"]; exists {
		if portNum, ok := port.(float64); ok {
			if portNum <= 0 || portNum > 65535 {
				return fmt.Errorf("email port must be between 1 and 65535")
			}
		} else {
			return fmt.Errorf("email port must be a number")
		}
	}

	return nil
}
