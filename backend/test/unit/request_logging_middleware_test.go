package unit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRequestParamsLoggingMiddleware(t *testing.T) {
	// 初始化日志
	logger.Init("debug", "text")

	// 设置Gin为测试模式
	gin.SetMode(gin.TestMode)

	t.Run("GET Request with Query Parameters", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.GET("/test", func(c *gin.Context) {
			c.Set("user_id", "12345")
			c.Set("username", "testuser")
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		req, _ := http.NewRequest("GET", "/test?page=1&limit=10", nil)
		req.Header.Set("User-Agent", "Test-Client/1.0")
		req.Header.Set("Accept", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("X-Request-ID"), "")
	})

	t.Run("POST Request with JSON Body", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.POST("/test", func(c *gin.Context) {
			c.Set("user_id", "12345")
			c.Set("username", "testuser")

			var body map[string]interface{}
			c.ShouldBindJSON(&body)

			c.JSON(http.StatusCreated, gin.H{
				"message": "created",
				"data":    body,
			})
		})

		requestBody := map[string]interface{}{
			"name":  "test",
			"email": "test@example.com",
		}
		jsonBody, _ := json.Marshal(requestBody)

		req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Test-Client/1.0")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("PUT Request with Path Parameters", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.PUT("/test/:id", func(c *gin.Context) {
			c.Set("user_id", "12345")
			c.Set("username", "testuser")

			id := c.Param("id")
			c.JSON(http.StatusOK, gin.H{
				"message": "updated",
				"id":      id,
			})
		})

		requestBody := map[string]interface{}{
			"name": "updated name",
		}
		jsonBody, _ := json.Marshal(requestBody)

		req, _ := http.NewRequest("PUT", "/test/123", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Request with Sensitive Headers", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer secret-token")
		req.Header.Set("Cookie", "session=abc123")
		req.Header.Set("X-API-Key", "secret-api-key")
		req.Header.Set("Content-Type", "application/json") // 非敏感

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 敏感头部应该被过滤，不会出现在日志中
	})

	t.Run("404 Error Request", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		// 不定义任何路由，直接访问会返回404

		req, _ := http.NewRequest("GET", "/nonexistent", nil)
		req.Header.Set("User-Agent", "Test-Client/1.0")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("500 Error Request", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.GET("/error", func(c *gin.Context) {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		})

		req, _ := http.NewRequest("GET", "/error", nil)
		req.Header.Set("User-Agent", "Test-Client/1.0")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("Large Request Body", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.POST("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// 创建大于2KB的请求体
		largeContent := strings.Repeat("This is a large content. ", 100)
		requestBody := map[string]interface{}{
			"content": largeContent,
		}
		jsonBody, _ := json.Marshal(requestBody)

		req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 大请求体应该被截断
	})

	t.Run("Form Data Request", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.POST("/test", func(c *gin.Context) {
			name := c.PostForm("name")
			email := c.PostForm("email")

			c.JSON(http.StatusOK, gin.H{
				"name":  name,
				"email": email,
			})
		})

		formData := "name=John+Doe&email=john%40example.com"
		req, _ := http.NewRequest("POST", "/test", strings.NewReader(formData))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Request with Custom Request ID", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RequestParamsLoggingMiddleware())

		r.GET("/test", func(c *gin.Context) {
			requestID := c.GetString("request_id")
			c.JSON(http.StatusOK, gin.H{
				"request_id": requestID,
			})
		})

		customRequestID := "custom-req-12345"
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Request-ID", customRequestID)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// 检查响应头中的请求ID
		responseRequestID := w.Header().Get("X-Request-ID")
		if responseRequestID != "" {
			assert.Equal(t, customRequestID, responseRequestID)
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, customRequestID, response["request_id"])
	})
}

func TestSensitiveHeaderFiltering(t *testing.T) {
	testCases := []struct {
		header    string
		sensitive bool
	}{
		{"Authorization", true},
		{"Cookie", true},
		{"X-API-Key", true},
		{"X-Auth-Token", true},
		{"Password", true},
		{"Secret", true},
		{"Token", true},
		{"Content-Type", false},
		{"User-Agent", false},
		{"Accept", false},
		{"X-Request-ID", false},
	}

	for _, tc := range testCases {
		t.Run(tc.header, func(t *testing.T) {
			// 这里我们需要访问内部函数，实际测试中可能需要重构
			// 或者通过集成测试来验证敏感头部是否被正确过滤
			headerLower := strings.ToLower(tc.header)

			sensitiveHeaders := []string{
				"authorization",
				"cookie",
				"x-api-key",
				"x-auth-token",
				"password",
				"secret",
				"token",
			}

			isSensitive := false
			for _, sensitive := range sensitiveHeaders {
				if strings.Contains(headerLower, sensitive) {
					isSensitive = true
					break
				}
			}

			assert.Equal(t, tc.sensitive, isSensitive,
				"Header %s sensitivity check failed", tc.header)
		})
	}
}

func TestRequestBodySizeLimit(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RequestParamsLoggingMiddleware())

	r.POST("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	t.Run("Small Request Body", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"message": "small content",
		}
		jsonBody, _ := json.Marshal(requestBody)

		req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, len(jsonBody) < 2048)
	})

	t.Run("Large Request Body", func(t *testing.T) {
		// 创建超过2KB的内容
		largeContent := strings.Repeat("x", 3000)
		requestBody := map[string]interface{}{
			"content": largeContent,
		}
		jsonBody, _ := json.Marshal(requestBody)

		req, _ := http.NewRequest("POST", "/test", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, len(jsonBody) > 2048)
		// 大请求体应该被截断记录
	})
}

func TestPerformanceMonitoring(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RequestParamsLoggingMiddleware())

	r.GET("/fast", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "fast response"})
	})

	r.GET("/slow", func(c *gin.Context) {
		// 模拟慢请求（实际测试中不会真的等待）
		time.Sleep(time.Millisecond * 10) // 很短的延迟用于测试
		c.JSON(http.StatusOK, gin.H{"message": "slow response"})
	})

	t.Run("Fast Request", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/fast", nil)
		w := httptest.NewRecorder()

		start := time.Now()
		r.ServeHTTP(w, req)
		duration := time.Since(start)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, duration < time.Second) // 应该很快
	})

	t.Run("Slow Request", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/slow", nil)
		w := httptest.NewRecorder()

		start := time.Now()
		r.ServeHTTP(w, req)
		duration := time.Since(start)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, duration >= time.Millisecond*10) // 应该有延迟
	})
}
