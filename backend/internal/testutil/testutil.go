package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/pkg/snowflake"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestDB 测试数据库
type TestDB struct {
	DB *gorm.DB
}

// NewTestDB 创建测试数据库
func NewTestDB(t *testing.T) *TestDB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	// 自动迁移
	err = db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Message{},
		&model.Channel{},
		&model.Template{},
		&model.RoutingRule{},
		&model.SystemConfig{},
		&model.SendRecord{},
		&model.AuditLog{},
	)
	require.NoError(t, err)

	return &TestDB{DB: db}
}

// Close 关闭测试数据库
func (tdb *TestDB) Close() error {
	sqlDB, err := tdb.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Cleanup 清理测试数据
func (tdb *TestDB) Cleanup() error {
	tables := []string{
		"users", "roles", "permissions", "user_roles", "role_permissions",
		"messages", "channels", "templates", "routing_rules",
		"system_configs", "send_records", "audit_logs",
	}

	for _, table := range tables {
		if err := tdb.DB.Exec(fmt.Sprintf("DELETE FROM %s", table)).Error; err != nil {
			return err
		}
	}

	return nil
}

// TestRedis 测试Redis客户端
type TestRedis struct {
	Client *redis.Client
}

// NewTestRedis 创建测试Redis客户端
func NewTestRedis(t *testing.T) *TestRedis {
	// 使用内存Redis或跳过Redis相关测试
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15, // 使用测试数据库
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available, skipping test")
	}

	return &TestRedis{Client: client}
}

// Close 关闭Redis连接
func (tr *TestRedis) Close() error {
	return tr.Client.Close()
}

// Cleanup 清理Redis数据
func (tr *TestRedis) Cleanup() error {
	return tr.Client.FlushDB(context.Background()).Err()
}

// HTTPTestHelper HTTP测试助手
type HTTPTestHelper struct {
	Router *gin.Engine
	t      *testing.T
}

// NewHTTPTestHelper 创建HTTP测试助手
func NewHTTPTestHelper(t *testing.T, router *gin.Engine) *HTTPTestHelper {
	gin.SetMode(gin.TestMode)
	return &HTTPTestHelper{
		Router: router,
		t:      t,
	}
}

// GET 发送GET请求
func (h *HTTPTestHelper) GET(path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	h.Router.ServeHTTP(w, req)
	return w
}

// POST 发送POST请求
func (h *HTTPTestHelper) POST(path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody bytes.Buffer
	if body != nil {
		jsonData, err := json.Marshal(body)
		require.NoError(h.t, err)
		reqBody = *bytes.NewBuffer(jsonData)
	}

	req := httptest.NewRequest("POST", path, &reqBody)
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	h.Router.ServeHTTP(w, req)
	return w
}

// PUT 发送PUT请求
func (h *HTTPTestHelper) PUT(path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody bytes.Buffer
	if body != nil {
		jsonData, err := json.Marshal(body)
		require.NoError(h.t, err)
		reqBody = *bytes.NewBuffer(jsonData)
	}

	req := httptest.NewRequest("PUT", path, &reqBody)
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	h.Router.ServeHTTP(w, req)
	return w
}

// DELETE 发送DELETE请求
func (h *HTTPTestHelper) DELETE(path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("DELETE", path, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	h.Router.ServeHTTP(w, req)
	return w
}

// AssertJSON 断言JSON响应
func (h *HTTPTestHelper) AssertJSON(w *httptest.ResponseRecorder, expectedStatus int, expectedBody interface{}) {
	assert.Equal(h.t, expectedStatus, w.Code)
	assert.Equal(h.t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))

	if expectedBody != nil {
		var actualBody interface{}
		err := json.Unmarshal(w.Body.Bytes(), &actualBody)
		require.NoError(h.t, err)

		expectedJSON, err := json.Marshal(expectedBody)
		require.NoError(h.t, err)

		var expectedBodyParsed interface{}
		err = json.Unmarshal(expectedJSON, &expectedBodyParsed)
		require.NoError(h.t, err)

		assert.Equal(h.t, expectedBodyParsed, actualBody)
	}
}

// AssertSuccess 断言成功响应
func (h *HTTPTestHelper) AssertSuccess(w *httptest.ResponseRecorder, expectedData interface{}) {
	assert.Equal(h.t, http.StatusOK, w.Code)

	var response model.Response
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(h.t, err)

	assert.True(h.t, response.Success)
	assert.Equal(h.t, 200, response.Code)

	if expectedData != nil {
		expectedJSON, err := json.Marshal(expectedData)
		require.NoError(h.t, err)

		actualJSON, err := json.Marshal(response.Data)
		require.NoError(h.t, err)

		assert.JSONEq(h.t, string(expectedJSON), string(actualJSON))
	}
}

// AssertError 断言错误响应
func (h *HTTPTestHelper) AssertError(w *httptest.ResponseRecorder, expectedStatus int, expectedMessage string) {
	assert.Equal(h.t, expectedStatus, w.Code)

	var response model.Response
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(h.t, err)

	assert.False(h.t, response.Success)
	assert.Equal(h.t, expectedStatus, response.Code)
	if expectedMessage != "" {
		assert.Contains(h.t, response.Message, expectedMessage)
	}
}

// CreateTestUser 创建测试用户
func CreateTestUser(t *testing.T, db *gorm.DB) *model.User {
	user := &model.User{
		Username: "testuser",
		Email:    "test@example.com",
		FullName: "Test User",
		Status:   model.StatusActive,
	}
	err := user.SetPassword("password123")
	require.NoError(t, err)

	err = db.Create(user).Error
	require.NoError(t, err)

	return user
}

// CreateTestChannel 创建测试渠道
func CreateTestChannel(t *testing.T, db *gorm.DB) *model.Channel {
	channel := &model.Channel{
		Name:        "Test Email Channel",
		Type:        model.ChannelTypeEmail,
		Description: "Test email channel",
		Status:      model.ChannelStatusUnknown,
		AuthConfig: model.JSON{
			"host":     "smtp.example.com",
			"port":     587,
			"username": "test@example.com",
			"password": "password",
		},
		Settings: model.JSON{
			"timeout": 30,
		},
	}

	err := db.Create(channel).Error
	require.NoError(t, err)

	return channel
}

// CreateTestMessage 创建测试消息
func CreateTestMessage(t *testing.T, db *gorm.DB) *model.Message {
	message := &model.Message{
		ID:          snowflake.GenerateIDString(),
		Title:       "Test Message",
		Content:     "This is a test message",
		ContentType: model.ContentTypeText,
		Recipient:   "test@example.com",
		Source:      "test",
		Priority:    model.PriorityMedium,
		Status:      model.MessageStatusPending,
	}

	err := db.Create(message).Error
	require.NoError(t, err)

	return message
}

// CreateTestTemplate 创建测试模板
func CreateTestTemplate(t *testing.T, db *gorm.DB) *model.Template {
	template := &model.Template{
		Name:    "Test Template",
		Type:    model.ChannelTypeEmail,
		Subject: "Test Subject: {{.title}}",
		Content: "Hello {{.name}}, this is a test message: {{.content}}",
		Variables: model.TemplateVariables{
			{
				Key:     "title",
				Value:   "Title",
				Example: "Test Title",
			},
		},
		Status:    model.TemplateStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := db.Create(template).Error
	require.NoError(t, err)

	return template
}

// CreateTestRoutingRule 创建测试路由规则
func CreateTestRoutingRule(t *testing.T, db *gorm.DB, channelID uint) *model.RoutingRule {
	rule := &model.RoutingRule{
		Name:        "Test Routing Rule",
		Description: "Test routing rule",
		Priority:    "high",
		Conditions: model.JSON{
			"source": "test",
		},
		Actions: model.JSON{
			"channel_ids": []uint{channelID},
			"strategy":    "single",
		},
		Enabled: true,
	}

	err := db.Create(rule).Error
	require.NoError(t, err)

	return rule
}

// WaitForCondition 等待条件满足
func WaitForCondition(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
		case <-timer.C:
			t.Fatalf("Timeout waiting for condition: %s", message)
		}
	}
}

// AssertEventually 断言最终条件
func AssertEventually(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	WaitForCondition(t, condition, timeout, message)
}
