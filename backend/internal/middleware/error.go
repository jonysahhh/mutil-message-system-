package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"github.com/gin-gonic/gin"
)

// ErrorHandlingMiddleware 错误处理中间件
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录panic信息
				logger.Error("Panic recovered: %v\nStack trace:\n%s", err, debug.Stack())

				// 返回内部服务器错误
				if !c.Writer.Written() {
					c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Internal server error"))
				}
				c.Abort()
			}
		}()

		c.Next()

		// 处理错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			handleError(c, err.Err)
		}
	}
}

// handleError 处理错误
func handleError(c *gin.Context, err error) {
	if c.Writer.Written() {
		return
	}

	// 根据错误类型返回不同的HTTP状态码
	switch e := err.(type) {
	case *ValidationError:
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, e.Message))
	case *AuthenticationError:
		c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, e.Message))
	case *AuthorizationError:
		c.JSON(http.StatusForbidden, model.ErrorResponseWithCode(403, e.Message))
	case *NotFoundError:
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, e.Message))
	case *ConflictError:
		c.JSON(http.StatusConflict, model.ErrorResponseWithCode(409, e.Message))
	case *RateLimitError:
		c.JSON(http.StatusTooManyRequests, model.ErrorResponseWithCode(429, e.Message))
	case *BusinessError:
		c.JSON(http.StatusUnprocessableEntity, model.ErrorResponseWithCode(422, e.Message))
	default:
		// 记录未知错误
		logger.Error("Unhandled error: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Internal server error"))
	}
}

// CustomError 自定义错误接口
type CustomError interface {
	error
	Code() int
	Message() string
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

func (e *ValidationError) Code() int {
	return 400
}

// NewValidationError 创建验证错误
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// AuthenticationError 认证错误
type AuthenticationError struct {
	Message string `json:"message"`
}

func (e *AuthenticationError) Error() string {
	return e.Message
}

func (e *AuthenticationError) Code() int {
	return 401
}

// NewAuthenticationError 创建认证错误
func NewAuthenticationError(message string) *AuthenticationError {
	return &AuthenticationError{Message: message}
}

// AuthorizationError 授权错误
type AuthorizationError struct {
	Message string `json:"message"`
}

func (e *AuthorizationError) Error() string {
	return e.Message
}

func (e *AuthorizationError) Code() int {
	return 403
}

// NewAuthorizationError 创建授权错误
func NewAuthorizationError(message string) *AuthorizationError {
	return &AuthorizationError{Message: message}
}

// NotFoundError 未找到错误
type NotFoundError struct {
	Resource string `json:"resource"`
	Message  string `json:"message"`
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found: %s", e.Resource, e.Message)
}

func (e *NotFoundError) Code() int {
	return 404
}

// NewNotFoundError 创建未找到错误
func NewNotFoundError(resource, message string) *NotFoundError {
	return &NotFoundError{
		Resource: resource,
		Message:  message,
	}
}

// ConflictError 冲突错误
type ConflictError struct {
	Message string `json:"message"`
}

func (e *ConflictError) Error() string {
	return e.Message
}

func (e *ConflictError) Code() int {
	return 409
}

// NewConflictError 创建冲突错误
func NewConflictError(message string) *ConflictError {
	return &ConflictError{Message: message}
}

// RateLimitError 限流错误
type RateLimitError struct {
	Message string `json:"message"`
}

func (e *RateLimitError) Error() string {
	return e.Message
}

func (e *RateLimitError) Code() int {
	return 429
}

// NewRateLimitError 创建限流错误
func NewRateLimitError(message string) *RateLimitError {
	return &RateLimitError{Message: message}
}

// BusinessError 业务错误
type BusinessError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("business error [%s]: %s", e.Code, e.Message)
}

// NewBusinessError 创建业务错误
func NewBusinessError(code, message string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
	}
}

// TimeoutMiddleware 超时中间件
func TimeoutMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 这里可以实现请求超时处理
		// 由于Gin的限制，实现较为复杂，这里提供基本框架
		c.Next()
	}
}

// ValidationMiddleware 验证中间件
func ValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有验证错误
		if len(c.Errors) > 0 {
			var validationErrors []ValidationError
			for _, err := range c.Errors {
				if ve, ok := err.Err.(*ValidationError); ok {
					validationErrors = append(validationErrors, *ve)
				}
			}

			if len(validationErrors) > 0 {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"code":    400,
					"message": "Validation failed",
					"errors":  validationErrors,
				})
				c.Abort()
				return
			}
		}
	}
}

// NotFoundHandler 404处理器
func NotFoundHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Endpoint not found"))
	}
}

// MethodNotAllowedHandler 405处理器
func MethodNotAllowedHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, model.ErrorResponseWithCode(405, "Method not allowed"))
	}
}
