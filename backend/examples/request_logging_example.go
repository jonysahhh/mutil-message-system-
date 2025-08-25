package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main4() {
	// 初始化日志
	logger.Init("info", "text")

	// 创建Gin引擎
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 添加请求参数日志中间件
	r.Use(middleware.RequestParamsLoggingMiddleware())

	// 定义测试路由
	setupTestRoutes(r)

	fmt.Println("🚀 Request Logging Middleware Demo")
	fmt.Println(strings.Repeat("=", 50))

	// 示例1: GET请求带查询参数
	fmt.Println("\n📝 Example 1: GET request with query parameters")
	testGETRequest(r)

	// 示例2: POST请求带JSON body
	fmt.Println("\n📝 Example 2: POST request with JSON body")
	testPOSTRequest(r)

	// 示例3: PUT请求带路径参数
	fmt.Println("\n📝 Example 3: PUT request with path parameters")
	testPUTRequest(r)

	// 示例4: 请求失败的情况
	fmt.Println("\n📝 Example 4: Failed request (404)")
	testFailedRequest(r)

	// 示例5: 慢请求
	fmt.Println("\n📝 Example 5: Slow request")
	testSlowRequest(r)

	fmt.Println("\n🎉 Demo completed!")
}

func setupTestRoutes(r *gin.Engine) {
	// GET路由 - 查询参数
	r.GET("/api/users", func(c *gin.Context) {
		// 模拟用户认证
		c.Set("user_id", "12345")
		c.Set("username", "testuser")

		users := []map[string]interface{}{
			{"id": 1, "name": "Alice", "email": "alice@example.com"},
			{"id": 2, "name": "Bob", "email": "bob@example.com"},
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "success",
			"data":    users,
		})
	})

	// POST路由 - JSON body
	r.POST("/api/messages", func(c *gin.Context) {
		c.Set("user_id", "12345")
		c.Set("username", "testuser")

		var request map[string]interface{}
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "Invalid JSON",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"code":    201,
			"message": "Message created successfully",
			"data": gin.H{
				"id":      "msg_12345",
				"content": request["content"],
				"status":  "pending",
			},
		})
	})

	// PUT路由 - 路径参数
	r.PUT("/api/messages/:id", func(c *gin.Context) {
		c.Set("user_id", "12345")
		c.Set("username", "testuser")

		messageID := c.Param("id")

		var request map[string]interface{}
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "Invalid JSON",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "Message updated successfully",
			"data": gin.H{
				"id":      messageID,
				"content": request["content"],
				"status":  "updated",
			},
		})
	})

	// 慢请求路由
	r.GET("/api/slow", func(c *gin.Context) {
		// 模拟慢请求
		// time.Sleep(6 * time.Second) // 注释掉以避免实际等待
		c.JSON(http.StatusOK, gin.H{
			"message": "This is a slow response",
		})
	})

	// 错误路由
	r.GET("/api/error", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "Internal server error",
			"error":   "Something went wrong",
		})
	})
}

func testGETRequest(r *gin.Engine) {
	req, _ := http.NewRequest("GET", "/api/users?page=1&limit=10&sort=name&filter=active", nil)
	req.Header.Set("User-Agent", "Test-Client/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Client-Version", "1.2.3")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	fmt.Printf("Response Status: %d\n", w.Code)
	fmt.Printf("Response Body: %s\n", w.Body.String())
}

func testPOSTRequest(r *gin.Engine) {
	requestBody := map[string]interface{}{
		"title":     "Test Message",
		"content":   "This is a test message content",
		"recipient": "user@example.com",
		"channel":   "email",
		"priority":  "high",
		"metadata": map[string]interface{}{
			"source":    "api",
			"campaign":  "test_campaign",
			"user_type": "premium",
		},
	}

	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/api/messages", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Test-Client/1.0")
	req.Header.Set("Authorization", "Bearer test-token-12345")
	req.Header.Set("X-Request-ID", "req_test_001")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	fmt.Printf("Response Status: %d\n", w.Code)
	fmt.Printf("Response Body: %s\n", w.Body.String())
}

func testPUTRequest(r *gin.Engine) {
	requestBody := map[string]interface{}{
		"content": "Updated message content",
		"status":  "active",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("PUT", "/api/messages/msg_12345", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Test-Client/1.0")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	fmt.Printf("Response Status: %d\n", w.Code)
	fmt.Printf("Response Body: %s\n", w.Body.String())
}

func testFailedRequest(r *gin.Engine) {
	req, _ := http.NewRequest("GET", "/api/nonexistent", nil)
	req.Header.Set("User-Agent", "Test-Client/1.0")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	fmt.Printf("Response Status: %d\n", w.Code)
	fmt.Printf("Response Body: %s\n", w.Body.String())
}

func testSlowRequest(r *gin.Engine) {
	req, _ := http.NewRequest("GET", "/api/slow", nil)
	req.Header.Set("User-Agent", "Test-Client/1.0")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	fmt.Printf("Response Status: %d\n", w.Code)
	fmt.Printf("Response Body: %s\n", w.Body.String())
}

// 演示不同类型的请求体
func demonstrateRequestBodyTypes() {
	fmt.Println("\n📋 Request Body Types Demo")

	// JSON请求体
	jsonBody := `{
		"name": "John Doe",
		"email": "john@example.com",
		"age": 30,
		"preferences": {
			"language": "en",
			"timezone": "UTC"
		}
	}`

	// 表单请求体
	formBody := "name=John+Doe&email=john%40example.com&age=30"

	// 大请求体（会被截断）
	largeBody := strings.Repeat("This is a large request body. ", 100)

	fmt.Printf("JSON Body Length: %d bytes\n", len(jsonBody))
	fmt.Printf("Form Body Length: %d bytes\n", len(formBody))
	fmt.Printf("Large Body Length: %d bytes\n", len(largeBody))
}

// 演示敏感信息过滤
func demonstrateSensitiveHeaderFiltering() {
	fmt.Println("\n🔒 Sensitive Header Filtering Demo")

	sensitiveHeaders := map[string]string{
		"Authorization": "Bearer secret-token-12345",
		"Cookie":        "session=abc123; user=john",
		"X-API-Key":     "api-key-secret-67890",
		"X-Auth-Token":  "auth-token-secret",
		"Password":      "user-password-123",
		"Content-Type":  "application/json", // 非敏感
		"User-Agent":    "Test-Client/1.0",  // 非敏感
	}

	fmt.Println("Headers that will be logged:")
	for header, value := range sensitiveHeaders {
		if !isSensitiveHeader(header) {
			fmt.Printf("  %s: %s\n", header, value)
		} else {
			fmt.Printf("  %s: [FILTERED]\n", header)
		}
	}
}

// 简化版的敏感头部检查函数（用于演示）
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

// 演示性能监控
func demonstratePerformanceMonitoring() {
	fmt.Println("\n⏱️ Performance Monitoring Demo")

	// 模拟不同响应时间的请求
	scenarios := []struct {
		name     string
		duration string
		warning  bool
	}{
		{"Fast Request", "50ms", false},
		{"Normal Request", "200ms", false},
		{"Slow Request", "1.5s", false},
		{"Very Slow Request", "6s", true}, // 会触发慢请求警告
	}

	for _, scenario := range scenarios {
		fmt.Printf("Scenario: %s (Duration: %s)", scenario.name, scenario.duration)
		if scenario.warning {
			fmt.Printf(" ⚠️ Would trigger slow request warning")
		}
		fmt.Println()
	}
}

// 演示日志级别和图标
func demonstrateLogLevelsAndIcons() {
	fmt.Println("\n📊 Log Levels and Icons Demo")

	statusCodes := []struct {
		code    int
		message string
		icon    string
		level   string
	}{
		{200, "OK", "✅", "INFO"},
		{201, "Created", "✅", "INFO"},
		{301, "Moved Permanently", "↩️", "INFO"},
		{400, "Bad Request", "⚠️", "WARN"},
		{401, "Unauthorized", "⚠️", "WARN"},
		{404, "Not Found", "⚠️", "WARN"},
		{500, "Internal Server Error", "❌", "ERROR"},
		{502, "Bad Gateway", "❌", "ERROR"},
	}

	for _, status := range statusCodes {
		fmt.Printf("Status %d (%s): %s %s level\n",
			status.code, status.message, status.icon, status.level)
	}
}
