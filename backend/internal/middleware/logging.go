package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"multi-message-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// LoggingMiddleware 日志中间件
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// 记录请求日志
		logger.Info("HTTP %s %s %d %s %s %s",
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.ErrorMessage,
		)
		return ""
	})

}

// DetailedLoggingMiddleware 详细日志中间件
func DetailedLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()

		// 读取请求体
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 创建响应写入器
		writer := &responseWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer

		// 记录请求信息
		logger.Debug("Request started: %s %s from %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
		)

		if len(requestBody) > 0 && len(requestBody) < 1024 {
			logger.Debug("Request body: %s", string(requestBody))
		}

		// 处理请求
		c.Next()

		// 计算处理时间
		latency := time.Since(start)

		// 记录响应信息
		logger.Info("Request completed: %s %s %d %v %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
			c.ClientIP(),
		)

		// 记录响应体（仅在调试模式下）
		if logger.IsDebugEnabled() && writer.body.Len() > 0 && writer.body.Len() < 1024 {
			logger.Debug("Response body: %s", writer.body.String())
		}

		// 记录错误
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.Error("Request error: %v", err.Err)
			}
		}
	}
}

// responseWriter 响应写入器
type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// Write 写入响应
func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// AccessLogMiddleware 访问日志中间件
func AccessLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理请求
		c.Next()

		// 记录访问日志
		accessLog := map[string]interface{}{
			"timestamp":  start.Format(time.RFC3339),
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"query":      c.Request.URL.RawQuery,
			"status":     c.Writer.Status(),
			"latency":    time.Since(start).Milliseconds(),
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
			"referer":    c.Request.Referer(),
			"request_id": c.GetHeader("X-Request-ID"),
		}

		// 添加用户信息（如果已认证）
		if userID, exists := c.Get("user_id"); exists {
			accessLog["user_id"] = userID
		}
		if username, exists := c.Get("username"); exists {
			accessLog["username"] = username
		}

		// 记录错误信息
		if len(c.Errors) > 0 {
			var errors []string
			for _, err := range c.Errors {
				errors = append(errors, err.Error())
			}
			accessLog["errors"] = errors
		}

		logger.InfoWithFields("Access log", accessLog)
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)

		c.Next()
	}
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	// 简单的请求ID生成，基于时间戳和随机字符串
	return uuid.New().String()
}

// RequestParamsLoggingMiddleware 请求参数详细日志中间件
func RequestParamsLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 获取请求ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
			c.Header("X-Request-ID", requestID)
		}
		c.Set("request_id", requestID)

		// 记录请求开始信息
		logRequestStart(c, requestID)

		// 处理请求
		c.Next()

		// 记录请求结束信息
		logRequestEnd(c, requestID, start)
	}
}

// logRequestStart 记录请求开始信息
func logRequestStart(c *gin.Context, requestID string) {
	// 基本请求信息
	requestInfo := map[string]interface{}{
		"request_id": requestID,
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"client_ip":  c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
		"timestamp":  time.Now().Format(time.RFC3339),
	}

	// 查询参数
	if c.Request.URL.RawQuery != "" {
		queryParams := make(map[string]interface{})
		for key, values := range c.Request.URL.Query() {
			if len(values) == 1 {
				queryParams[key] = values[0]
			} else {
				queryParams[key] = values
			}
		}
		requestInfo["query_params"] = queryParams
	}

	// 路径参数
	if len(c.Params) > 0 {
		pathParams := make(map[string]string)
		for _, param := range c.Params {
			pathParams[param.Key] = param.Value
		}
		requestInfo["path_params"] = pathParams
	}

	// 请求头（过滤敏感信息）
	headers := make(map[string]string)
	for key, values := range c.Request.Header {
		if !isSensitiveHeader(key) && len(values) > 0 {
			headers[key] = values[0]
		}
	}
	if len(headers) > 0 {
		requestInfo["headers"] = headers
	}

	// 请求体（仅对特定Content-Type且大小合理的请求）
	if shouldLogRequestBody(c) {
		if body := readRequestBody(c); body != "" {
			requestInfo["body"] = body
		}
	}

	// 用户信息（如果已认证）
	if userID, exists := c.Get("user_id"); exists {
		requestInfo["user_id"] = userID
	}
	if username, exists := c.Get("username"); exists {
		requestInfo["username"] = username
	}

	logger.InfoWithFields("🚀 Request started", requestInfo)
}

// logRequestEnd 记录请求结束信息
func logRequestEnd(c *gin.Context, requestID string, start time.Time) {
	duration := time.Since(start)

	responseInfo := map[string]interface{}{
		"request_id":  requestID,
		"method":      c.Request.Method,
		"path":        c.Request.URL.Path,
		"status_code": c.Writer.Status(),
		"duration_ms": duration.Milliseconds(),
		"duration":    duration.String(),
		"client_ip":   c.ClientIP(),
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	// 响应大小
	if size := c.Writer.Size(); size > 0 {
		responseInfo["response_size"] = size
	}

	// 用户信息
	if userID, exists := c.Get("user_id"); exists {
		responseInfo["user_id"] = userID
	}
	if username, exists := c.Get("username"); exists {
		responseInfo["username"] = username
	}

	// 错误信息
	if len(c.Errors) > 0 {
		var errors []string
		for _, err := range c.Errors {
			errors = append(errors, err.Error())
		}
		responseInfo["errors"] = errors
	}

	// 根据状态码选择日志级别和图标
	var logMessage string
	statusCode := c.Writer.Status()

	switch {
	case statusCode >= 200 && statusCode < 300:
		logMessage = "✅ Request completed successfully"
		logger.InfoWithFields(logMessage, responseInfo)
	case statusCode >= 300 && statusCode < 400:
		logMessage = "↩️ Request redirected"
		logger.InfoWithFields(logMessage, responseInfo)
	case statusCode >= 400 && statusCode < 500:
		logMessage = "⚠️ Request failed (client error)"
		logger.WarnWithFields(logMessage, responseInfo)
	case statusCode >= 500:
		logMessage = "❌ Request failed (server error)"
		logger.ErrorWithFields(logMessage, responseInfo)
	default:
		logMessage = "🔄 Request completed"
		logger.InfoWithFields(logMessage, responseInfo)
	}

	// 性能警告
	if duration > time.Second*5 {
		logger.WarnWithFields("🐌 Slow request detected", map[string]interface{}{
			"request_id": requestID,
			"path":       c.Request.URL.Path,
			"duration":   duration.String(),
			"threshold":  "5s",
		})
	}
}

// shouldLogRequestBody 判断是否应该记录请求体
func shouldLogRequestBody(c *gin.Context) bool {
	// 只记录特定方法的请求体
	if c.Request.Method != "POST" && c.Request.Method != "PUT" && c.Request.Method != "PATCH" {
		return false
	}

	// 检查Content-Type
	contentType := c.GetHeader("Content-Type")
	if contentType == "" {
		return false
	}

	// 只记录JSON和表单数据
	return strings.Contains(contentType, "application/json") ||
		strings.Contains(contentType, "application/x-www-form-urlencoded") ||
		strings.Contains(contentType, "multipart/form-data")
}

// readRequestBody 读取请求体
func readRequestBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}

	// 读取请求体
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}

	// 恢复请求体供后续处理使用
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// 限制日志大小
	if len(bodyBytes) > 2048 {
		return fmt.Sprintf("%s... (truncated, total: %d bytes)", string(bodyBytes[:2048]), len(bodyBytes))
	}

	// 尝试格式化JSON
	if strings.Contains(c.GetHeader("Content-Type"), "application/json") {
		var jsonObj interface{}
		if err := json.Unmarshal(bodyBytes, &jsonObj); err == nil {
			if formatted, err := json.MarshalIndent(jsonObj, "", "  "); err == nil {
				return string(formatted)
			}
		}
	}

	return string(bodyBytes)
}

// isSensitiveHeader 判断是否为敏感请求头
func isSensitiveHeader(header string) bool {
	sensitiveHeaders := []string{
		"authorization",
		"cookie",
		"x-api-key",
		"x-auth-token",
		"password",
		"secret",
		"token",
	}

	headerLower := strings.ToLower(header)
	for _, sensitive := range sensitiveHeaders {
		if strings.Contains(headerLower, sensitive) {
			return true
		}
	}
	return false
}
