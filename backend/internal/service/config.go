package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/pkg/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ConfigService 配置服务
type ConfigService struct {
	configRepo *repository.ConfigRepository
	manager    *config.Manager
	db         *gorm.DB
}

// NewConfigService 创建配置服务
func NewConfigService(configRepo *repository.ConfigRepository, db *gorm.DB, redisClient *redis.Client) *ConfigService {
	managerConfig := &config.ManagerConfig{
		CacheEnabled:    true,
		CacheTTL:        5 * time.Minute,
		RefreshInterval: time.Minute,
		RedisPrefix:     "config:",
	}

	manager := config.NewManager(db, redisClient, managerConfig)

	service := &ConfigService{
		configRepo: configRepo,
		manager:    manager,
		db:         db,
	}

	// 初始化默认配置
	service.initializeDefaultConfigs()

	return service
}

// Start 启动配置服务
func (s *ConfigService) Start(ctx context.Context) error {
	return s.manager.Start(ctx)
}

// GetConfig 获取配置
func (s *ConfigService) GetConfig(key string) (interface{}, error) {
	return s.manager.Get(key)
}

// GetConfigString 获取字符串配置
func (s *ConfigService) GetConfigString(key string, defaultValue string) string {
	return s.manager.GetString(key, defaultValue)
}

// GetConfigInt 获取整数配置
func (s *ConfigService) GetConfigInt(key string, defaultValue int) int {
	return s.manager.GetInt(key, defaultValue)
}

// GetConfigBool 获取布尔配置
func (s *ConfigService) GetConfigBool(key string, defaultValue bool) bool {
	return s.manager.GetBool(key, defaultValue)
}

// GetConfigFloat 获取浮点数配置
func (s *ConfigService) GetConfigFloat(key string, defaultValue float64) float64 {
	return s.manager.GetFloat(key, defaultValue)
}

// GetConfigDuration 获取时间间隔配置
func (s *ConfigService) GetConfigDuration(key string, defaultValue time.Duration) time.Duration {
	return s.manager.GetDuration(key, defaultValue)
}

// SetConfig 设置配置
func (s *ConfigService) SetConfig(key string, value interface{}, description string) error {
	return s.manager.Set(key, value, description)
}

// DeleteConfig 删除配置
func (s *ConfigService) DeleteConfig(key string) error {
	return s.manager.Delete(key)
}

// GetAllConfigs 获取所有配置
func (s *ConfigService) GetAllConfigs() (map[string]interface{}, error) {
	return s.manager.GetAll()
}

// GetConfigsByCategory 根据分类获取配置
func (s *ConfigService) GetConfigsByCategory(category string) (map[string]interface{}, error) {
	return s.manager.GetByCategory(category)
}

// GetConfigList 获取配置列表
func (s *ConfigService) GetConfigList(filter *ConfigFilter) ([]model.SystemConfig, int64, error) {
	return s.configRepo.GetConfigs(context.Background(), &repository.ConfigFilter{
		Category: filter.Category,
		Type:     filter.Type,
		Key:      filter.Key,
		Page:     filter.Page,
		Size:     filter.Size,
	})
}

// CreateConfig 创建配置
func (s *ConfigService) CreateConfig(ctx context.Context, config *model.SystemConfig) error {
	// 验证配置
	if err := s.validateConfig(config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// 检查键是否已存在
	exists, err := s.configRepo.ConfigExists(ctx, config.Key)
	if err != nil {
		return fmt.Errorf("failed to check config existence: %w", err)
	}
	if exists {
		return fmt.Errorf("config key already exists: %s", config.Key)
	}

	// 创建配置
	if err := s.configRepo.CreateConfig(ctx, config); err != nil {
		return fmt.Errorf("failed to create config: %w", err)
	}

	// 更新缓存
	s.manager.Set(config.Key, config.Value, config.Description)

	logger.Info("Created config: %s", config.Key)
	return nil
}

// UpdateConfig 更新配置
func (s *ConfigService) UpdateConfig(ctx context.Context, config *model.SystemConfig) error {
	// 验证配置
	if err := s.validateConfig(config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// 更新数据库
	if err := s.configRepo.UpdateConfig(ctx, config); err != nil {
		return fmt.Errorf("failed to update config: %w", err)
	}

	// 更新缓存
	s.manager.Set(config.Key, config.Value, config.Description)

	logger.Info("Updated config: %s", config.Key)
	return nil
}

// WatchConfig 监听配置变化
func (s *ConfigService) WatchConfig(key string, watcher config.ConfigWatcher) {
	s.manager.Watch(key, watcher)
}

// UnwatchConfig 取消监听配置变化
func (s *ConfigService) UnwatchConfig(key string, watcher config.ConfigWatcher) {
	s.manager.Unwatch(key, watcher)
}

// GetSystemSettings 获取系统设置
func (s *ConfigService) GetSystemSettings() *SystemSettings {
	return &SystemSettings{
		// 消息设置
		MessageRetryCount: s.GetConfigInt("message.retry_count", 3),
		MessageRetryDelay: s.GetConfigDuration("message.retry_delay", 30*time.Second),
		MessageTimeout:    s.GetConfigDuration("message.timeout", 5*time.Minute),
		MessageBatchSize:  s.GetConfigInt("message.batch_size", 100),

		// 队列设置
		QueueWorkerCount:       s.GetConfigInt("queue.worker_count", 10),
		QueueMaxLength:         s.GetConfigInt("queue.max_length", 10000),
		QueueVisibilityTimeout: s.GetConfigDuration("queue.visibility_timeout", 5*time.Minute),

		// 渠道设置
		ChannelHealthCheckInterval: s.GetConfigDuration("channel.health_check_interval", 5*time.Minute),
		ChannelTimeout:             s.GetConfigDuration("channel.timeout", 30*time.Second),

		// 监控设置
		MonitoringEnabled:  s.GetConfigBool("monitoring.enabled", true),
		MonitoringInterval: s.GetConfigDuration("monitoring.interval", time.Minute),
		AlertingEnabled:    s.GetConfigBool("alerting.enabled", true),

		// 安全设置
		JWTExpiration:     s.GetConfigDuration("security.jwt_expiration", 24*time.Hour),
		PasswordMinLength: s.GetConfigInt("security.password_min_length", 6),
		SessionTimeout:    s.GetConfigDuration("security.session_timeout", 30*time.Minute),

		// 系统设置
		SystemName:      s.GetConfigString("system.name", "Multi-Channel Message System"),
		SystemVersion:   s.GetConfigString("system.version", "1.0.0"),
		MaintenanceMode: s.GetConfigBool("system.maintenance_mode", false),
		DebugMode:       s.GetConfigBool("system.debug_mode", false),
	}
}

// UpdateSystemSettings 更新系统设置
func (s *ConfigService) UpdateSystemSettings(ctx context.Context, settings *SystemSettings) error {
	configs := map[string]interface{}{
		"message.retry_count":           settings.MessageRetryCount,
		"message.retry_delay":           settings.MessageRetryDelay.String(),
		"message.timeout":               settings.MessageTimeout.String(),
		"message.batch_size":            settings.MessageBatchSize,
		"queue.worker_count":            settings.QueueWorkerCount,
		"queue.max_length":              settings.QueueMaxLength,
		"queue.visibility_timeout":      settings.QueueVisibilityTimeout.String(),
		"channel.health_check_interval": settings.ChannelHealthCheckInterval.String(),
		"channel.timeout":               settings.ChannelTimeout.String(),
		"monitoring.enabled":            settings.MonitoringEnabled,
		"monitoring.interval":           settings.MonitoringInterval.String(),
		"alerting.enabled":              settings.AlertingEnabled,
		"security.jwt_expiration":       settings.JWTExpiration.String(),
		"security.password_min_length":  settings.PasswordMinLength,
		"security.session_timeout":      settings.SessionTimeout.String(),
		"system.name":                   settings.SystemName,
		"system.version":                settings.SystemVersion,
		"system.maintenance_mode":       settings.MaintenanceMode,
		"system.debug_mode":             settings.DebugMode,
	}

	for key, value := range configs {
		if err := s.SetConfig(key, value, ""); err != nil {
			return fmt.Errorf("failed to update config %s: %w", key, err)
		}
	}

	logger.Info("Updated system settings")
	return nil
}

// validateConfig 验证配置
func (s *ConfigService) validateConfig(config *model.SystemConfig) error {
	if config.Key == "" {
		return fmt.Errorf("config key is required")
	}

	if config.Value == "" {
		return fmt.Errorf("config value is required")
	}

	// 验证配置类型
	switch config.Type {
	case model.ConfigTypeString:
		// 字符串类型无需特殊验证
	case model.ConfigTypeNumber:
		// 验证是否为有效数字
		if _, err := strconv.ParseFloat(config.Value, 64); err != nil {
			return fmt.Errorf("invalid number value: %s", config.Value)
		}
	case model.ConfigTypeBoolean:
		// 验证是否为有效布尔值
		if _, err := strconv.ParseBool(config.Value); err != nil {
			return fmt.Errorf("invalid boolean value: %s", config.Value)
		}
	case model.ConfigTypeJSON:
		// 验证是否为有效JSON
		if err := json.Unmarshal([]byte(config.Value), &map[string]interface{}{}); err != nil {
			return fmt.Errorf("invalid JSON value: %s", config.Value)
		}
	}

	return nil
}

// initializeDefaultConfigs 初始化默认配置
func (s *ConfigService) initializeDefaultConfigs() {
	defaultConfigs := []model.SystemConfig{
		{Key: "message.retry_count", Value: "3", Type: model.ConfigTypeNumber, Category: "message", Description: "消息重试次数"},
		{Key: "message.retry_delay", Value: "30s", Type: model.ConfigTypeString, Category: "message", Description: "消息重试延迟"},
		{Key: "message.timeout", Value: "5m", Type: model.ConfigTypeString, Category: "message", Description: "消息处理超时时间"},
		{Key: "message.batch_size", Value: "100", Type: model.ConfigTypeNumber, Category: "message", Description: "批量处理消息数量"},

		{Key: "queue.worker_count", Value: "10", Type: model.ConfigTypeNumber, Category: "queue", Description: "队列工作者数量"},
		{Key: "queue.max_length", Value: "10000", Type: model.ConfigTypeNumber, Category: "queue", Description: "队列最大长度"},
		{Key: "queue.visibility_timeout", Value: "5m", Type: model.ConfigTypeString, Category: "queue", Description: "队列可见性超时"},

		{Key: "channel.health_check_interval", Value: "5m", Type: model.ConfigTypeString, Category: "channel", Description: "渠道健康检查间隔"},
		{Key: "channel.timeout", Value: "30s", Type: model.ConfigTypeString, Category: "channel", Description: "渠道请求超时时间"},

		{Key: "monitoring.enabled", Value: "true", Type: model.ConfigTypeBoolean, Category: "monitoring", Description: "启用监控"},
		{Key: "monitoring.interval", Value: "1m", Type: model.ConfigTypeString, Category: "monitoring", Description: "监控数据收集间隔"},
		{Key: "alerting.enabled", Value: "true", Type: model.ConfigTypeBoolean, Category: "alerting", Description: "启用告警"},

		{Key: "security.jwt_expiration", Value: "24h", Type: model.ConfigTypeString, Category: "security", Description: "JWT令牌过期时间"},
		{Key: "security.password_min_length", Value: "6", Type: model.ConfigTypeNumber, Category: "security", Description: "密码最小长度"},
		{Key: "security.session_timeout", Value: "30m", Type: model.ConfigTypeString, Category: "security", Description: "会话超时时间"},

		{Key: "system.name", Value: "Multi-Channel Message System", Type: model.ConfigTypeString, Category: "system", Description: "系统名称"},
		{Key: "system.version", Value: "1.0.0", Type: model.ConfigTypeString, Category: "system", Description: "系统版本"},
		{Key: "system.maintenance_mode", Value: "false", Type: model.ConfigTypeBoolean, Category: "system", Description: "维护模式"},
		{Key: "system.debug_mode", Value: "false", Type: model.ConfigTypeBoolean, Category: "system", Description: "调试模式"},
	}

	for _, config := range defaultConfigs {
		// 检查配置是否已存在
		exists, err := s.configRepo.ConfigExists(context.Background(), config.Key)
		if err != nil {
			logger.Error("Failed to check config existence: %v", err)
			continue
		}

		if !exists {
			if err := s.configRepo.CreateConfig(context.Background(), &config); err != nil {
				logger.Error("Failed to create default config %s: %v", config.Key, err)
			} else {
				logger.Debug("Created default config: %s", config.Key)
			}
		}
	}

	logger.Info("Initialized default configurations")
}

// ConfigFilter 配置过滤器
type ConfigFilter struct {
	Category string `json:"category"`
	Type     string `json:"type"`
	Key      string `json:"key"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}

// SystemSettings 系统设置
type SystemSettings struct {
	// 消息设置
	MessageRetryCount int           `json:"message_retry_count"`
	MessageRetryDelay time.Duration `json:"message_retry_delay"`
	MessageTimeout    time.Duration `json:"message_timeout"`
	MessageBatchSize  int           `json:"message_batch_size"`

	// 队列设置
	QueueWorkerCount       int           `json:"queue_worker_count"`
	QueueMaxLength         int           `json:"queue_max_length"`
	QueueVisibilityTimeout time.Duration `json:"queue_visibility_timeout"`

	// 渠道设置
	ChannelHealthCheckInterval time.Duration `json:"channel_health_check_interval"`
	ChannelTimeout             time.Duration `json:"channel_timeout"`

	// 监控设置
	MonitoringEnabled  bool          `json:"monitoring_enabled"`
	MonitoringInterval time.Duration `json:"monitoring_interval"`
	AlertingEnabled    bool          `json:"alerting_enabled"`

	// 安全设置
	JWTExpiration     time.Duration `json:"jwt_expiration"`
	PasswordMinLength int           `json:"password_min_length"`
	SessionTimeout    time.Duration `json:"session_timeout"`

	// 系统设置
	SystemName      string `json:"system_name"`
	SystemVersion   string `json:"system_version"`
	MaintenanceMode bool   `json:"maintenance_mode"`
	DebugMode       bool   `json:"debug_mode"`
}
