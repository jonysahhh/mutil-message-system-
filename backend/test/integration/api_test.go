package integration

import (
	"net/http"
	"testing"

	"multi-message-system/internal/model"
	"multi-message-system/internal/testutil"

	"github.com/gin-gonic/gin"
)

func TestAuthAPI(t *testing.T) {
	// 设置测试环境
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建测试路由
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 这里应该设置完整的路由，简化示例
	router.POST("/api/v1/auth/login", func(c *gin.Context) {
		var req model.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request"))
			return
		}

		// 简化的登录逻辑
		if req.Username == "testuser" && req.Password == "password123" {
			c.JSON(http.StatusOK, model.SuccessResponse(map[string]interface{}{
				"token": "test-jwt-token",
				"user": map[string]interface{}{
					"id":       1,
					"username": "testuser",
					"email":    "test@example.com",
				},
			}))
		} else {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Invalid credentials"))
		}
	})

	// 创建HTTP测试助手
	helper := testutil.NewHTTPTestHelper(t, router)

	t.Run("successful login", func(t *testing.T) {
		loginReq := model.LoginRequest{
			Username: "testuser",
			Password: "password123",
		}

		w := helper.POST("/api/v1/auth/login", loginReq, nil)

		helper.AssertSuccess(w, map[string]interface{}{
			"token": "test-jwt-token",
			"user": map[string]interface{}{
				"id":       float64(1), // JSON数字默认为float64
				"username": "testuser",
				"email":    "test@example.com",
			},
		})
	})

	t.Run("invalid credentials", func(t *testing.T) {
		loginReq := model.LoginRequest{
			Username: "testuser",
			Password: "wrongpassword",
		}

		w := helper.POST("/api/v1/auth/login", loginReq, nil)
		helper.AssertError(w, http.StatusUnauthorized, "Invalid credentials")
	})

	t.Run("invalid request format", func(t *testing.T) {
		w := helper.POST("/api/v1/auth/login", "invalid json", nil)
		helper.AssertError(w, http.StatusBadRequest, "Invalid request")
	})
}

func TestMessageAPI(t *testing.T) {
	// 设置测试环境
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	// 创建测试路由
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 简化的消息接收端点
	router.POST("/api/v1/messages", func(c *gin.Context) {
		var req struct {
			Title     string `json:"title"`
			Content   string `json:"content"`
			Recipient string `json:"recipient"`
			Source    string `json:"source"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request"))
			return
		}

		// 验证必填字段
		if req.Content == "" || req.Recipient == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Content and recipient are required"))
			return
		}

		// 返回成功响应
		c.JSON(http.StatusOK, model.SuccessResponse(map[string]interface{}{
			"message_id": "msg-001",
			"status":     "queued",
		}))
	})

	// 获取消息列表端点
	router.GET("/api/v1/messages", func(c *gin.Context) {
		// 模拟消息列表
		messages := []map[string]interface{}{
			{
				"id":        "msg-001",
				"title":     "Test Message",
				"content":   "Test content",
				"recipient": "test@example.com",
				"status":    "sent",
			},
		}

		c.JSON(http.StatusOK, model.SuccessResponse(map[string]interface{}{
			"list":  messages,
			"total": 1,
			"page":  1,
			"size":  10,
		}))
	})

	helper := testutil.NewHTTPTestHelper(t, router)

	t.Run("send message successfully", func(t *testing.T) {
		messageReq := map[string]interface{}{
			"title":     "Test Message",
			"content":   "This is a test message",
			"recipient": "test@example.com",
			"source":    "api",
		}

		w := helper.POST("/api/v1/messages", messageReq, nil)

		helper.AssertSuccess(w, map[string]interface{}{
			"message_id": "msg-001",
			"status":     "queued",
		})
	})

	t.Run("send message with missing content", func(t *testing.T) {
		messageReq := map[string]interface{}{
			"title":     "Test Message",
			"recipient": "test@example.com",
		}

		w := helper.POST("/api/v1/messages", messageReq, nil)
		helper.AssertError(w, http.StatusBadRequest, "Content and recipient are required")
	})

	t.Run("get messages list", func(t *testing.T) {
		w := helper.GET("/api/v1/messages", nil)

		expectedData := map[string]interface{}{
			"list": []interface{}{
				map[string]interface{}{
					"id":        "msg-001",
					"title":     "Test Message",
					"content":   "Test content",
					"recipient": "test@example.com",
					"status":    "sent",
				},
			},
			"total": float64(1),
			"page":  float64(1),
			"size":  float64(10),
		}

		helper.AssertSuccess(w, expectedData)
	})
}

func TestChannelAPI(t *testing.T) {
	// 设置测试环境
	testDB := testutil.NewTestDB(t)
	defer testDB.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 模拟认证中间件
	router.Use(func(c *gin.Context) {
		// 简化的认证检查
		token := c.GetHeader("Authorization")
		if token != "Bearer test-token" {
			c.JSON(http.StatusUnauthorized, model.ErrorResponseWithCode(401, "Unauthorized"))
			c.Abort()
			return
		}
		c.Set("user_id", uint(1))
		c.Next()
	})

	// 创建渠道端点
	router.POST("/api/v1/channels", func(c *gin.Context) {
		var req struct {
			Name        string                 `json:"name"`
			Type        string                 `json:"type"`
			Description string                 `json:"description"`
			AuthConfig  map[string]interface{} `json:"auth_config"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request"))
			return
		}

		if req.Name == "" || req.Type == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Name and type are required"))
			return
		}

		c.JSON(http.StatusCreated, model.SuccessResponse(map[string]interface{}{
			"id":          1,
			"name":        req.Name,
			"type":        req.Type,
			"description": req.Description,
			"status":      "active",
		}))
	})

	// 获取渠道列表端点
	router.GET("/api/v1/channels", func(c *gin.Context) {
		channels := []map[string]interface{}{
			{
				"id":          1,
				"name":        "Email Channel",
				"type":        "email",
				"description": "SMTP email channel",
				"status":      "active",
			},
		}

		c.JSON(http.StatusOK, model.SuccessResponse(map[string]interface{}{
			"list":  channels,
			"total": 1,
		}))
	})

	helper := testutil.NewHTTPTestHelper(t, router)
	authHeaders := map[string]string{
		"Authorization": "Bearer test-token",
	}

	t.Run("create channel successfully", func(t *testing.T) {
		channelReq := map[string]interface{}{
			"name":        "Test Email Channel",
			"type":        "email",
			"description": "Test email channel",
			"auth_config": map[string]interface{}{
				"host":     "smtp.example.com",
				"username": "test@example.com",
				"password": "password",
			},
		}

		w := helper.POST("/api/v1/channels", channelReq, authHeaders)

		expectedData := map[string]interface{}{
			"id":          float64(1),
			"name":        "Test Email Channel",
			"type":        "email",
			"description": "Test email channel",
			"status":      "active",
		}

		helper.AssertJSON(w, http.StatusCreated, map[string]interface{}{
			"success": true,
			"code":    float64(201),
			"message": "Success",
			"data":    expectedData,
		})
	})

	t.Run("create channel without auth", func(t *testing.T) {
		channelReq := map[string]interface{}{
			"name": "Test Channel",
			"type": "email",
		}

		w := helper.POST("/api/v1/channels", channelReq, nil)
		helper.AssertError(w, http.StatusUnauthorized, "Unauthorized")
	})

	t.Run("get channels list", func(t *testing.T) {
		w := helper.GET("/api/v1/channels", authHeaders)

		expectedData := map[string]interface{}{
			"list": []interface{}{
				map[string]interface{}{
					"id":          float64(1),
					"name":        "Email Channel",
					"type":        "email",
					"description": "SMTP email channel",
					"status":      "active",
				},
			},
			"total": float64(1),
		}

		helper.AssertSuccess(w, expectedData)
	})
}
