package config

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Manager 配置管理器
type Manager struct {
	db           *gorm.DB
	redisClient  *redis.Client
	cache        map[string]*CacheItem
	cacheMutex   sync.RWMutex
	config       *ManagerConfig
	watchers     map[string][]ConfigWatcher
	watcherMutex sync.RWMutex
}

// ManagerConfig 管理器配置
type ManagerConfig struct {
	CacheEnabled    bool          `json:"cache_enabled"`
	CacheTTL        time.Duration `json:"cache_ttl"`
	RefreshInterval time.Duration `json:"refresh_interval"`
	RedisPrefix     string        `json:"redis_prefix"`
}

// CacheItem 缓存项
type CacheItem struct {
	Value     interface{} `json:"value"`
	ExpiresAt time.Time   `json:"expires_at"`
}

// ConfigWatcher 配置监听器
type ConfigWatcher interface {
	OnConfigChanged(key string, oldValue, newValue interface{})
}

// ConfigWatcherFunc 配置监听器函数类型
type ConfigWatcherFunc func(key string, oldValue, newValue interface{})

// OnConfigChanged 实现ConfigWatcher接口
func (f ConfigWatcherFunc) OnConfigChanged(key string, oldValue, newValue interface{}) {
	f(key, oldValue, newValue)
}

// NewManager 创建配置管理器
func NewManager(db *gorm.DB, redisClient *redis.Client, config *ManagerConfig) *Manager {
	if config == nil {
		config = &ManagerConfig{
			CacheEnabled:    true,
			CacheTTL:        5 * time.Minute,
			RefreshInterval: time.Minute,
			RedisPrefix:     "config:",
		}
	}

	return &Manager{
		db:          db,
		redisClient: redisClient,
		cache:       make(map[string]*CacheItem),
		config:      config,
		watchers:    make(map[string][]ConfigWatcher),
	}
}

// Start 启动配置管理器
func (m *Manager) Start(ctx context.Context) error {
	if m.config.CacheEnabled {
		go m.refreshCache(ctx)
	}

	logger.Info("Configuration manager started")
	return nil
}

// Get 获取配置值
func (m *Manager) Get(key string) (interface{}, error) {
	// 先从缓存获取
	if m.config.CacheEnabled {
		if value, found := m.getFromCache(key); found {
			return value, nil
		}
	}

	// 从Redis获取
	if m.redisClient != nil {
		if value, err := m.getFromRedis(key); err == nil {
			m.setCache(key, value)
			return value, nil
		}
	}

	// 从数据库获取
	value, err := m.getFromDB(key)
	if err != nil {
		return nil, err
	}

	// 更新缓存和Redis
	if m.config.CacheEnabled {
		m.setCache(key, value)
	}
	if m.redisClient != nil {
		m.setRedis(key, value)
	}

	return value, nil
}

// GetString 获取字符串配置
func (m *Manager) GetString(key string, defaultValue string) string {
	value, err := m.Get(key)
	if err != nil {
		return defaultValue
	}

	if str, ok := value.(string); ok {
		return str
	}

	return defaultValue
}

// GetInt 获取整数配置
func (m *Manager) GetInt(key string, defaultValue int) int {
	value, err := m.Get(key)
	if err != nil {
		return defaultValue
	}

	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}

	return defaultValue
}

// GetBool 获取布尔配置
func (m *Manager) GetBool(key string, defaultValue bool) bool {
	value, err := m.Get(key)
	if err != nil {
		return defaultValue
	}

	switch v := value.(type) {
	case bool:
		return v
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}

	return defaultValue
}

// GetFloat 获取浮点数配置
func (m *Manager) GetFloat(key string, defaultValue float64) float64 {
	value, err := m.Get(key)
	if err != nil {
		return defaultValue
	}

	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}

	return defaultValue
}

// GetDuration 获取时间间隔配置
func (m *Manager) GetDuration(key string, defaultValue time.Duration) time.Duration {
	value, err := m.Get(key)
	if err != nil {
		return defaultValue
	}

	switch v := value.(type) {
	case string:
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	case int64:
		return time.Duration(v)
	case float64:
		return time.Duration(v)
	}

	return defaultValue
}

// Set 设置配置值
func (m *Manager) Set(key string, value interface{}, description string) error {
	oldValue, _ := m.Get(key)

	// 保存到数据库
	if err := m.setDB(key, value, description); err != nil {
		return err
	}

	// 更新缓存和Redis
	if m.config.CacheEnabled {
		m.setCache(key, value)
	}
	if m.redisClient != nil {
		m.setRedis(key, value)
	}

	// 通知监听器
	m.notifyWatchers(key, oldValue, value)

	logger.Info("Configuration updated: %s", key)
	return nil
}

// Delete 删除配置
func (m *Manager) Delete(key string) error {
	oldValue, _ := m.Get(key)

	// 从数据库删除
	if err := m.deleteDB(key); err != nil {
		return err
	}

	// 从缓存和Redis删除
	m.deleteCache(key)
	if m.redisClient != nil {
		m.deleteRedis(key)
	}

	// 通知监听器
	m.notifyWatchers(key, oldValue, nil)

	logger.Info("Configuration deleted: %s", key)
	return nil
}

// GetAll 获取所有配置
func (m *Manager) GetAll() (map[string]interface{}, error) {
	var configs []model.SystemConfig
	if err := m.db.Find(&configs).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, config := range configs {
		result[config.Key] = config.Value
	}

	return result, nil
}

// GetByCategory 根据分类获取配置
func (m *Manager) GetByCategory(category string) (map[string]interface{}, error) {
	var configs []model.SystemConfig
	if err := m.db.Where("category = ?", category).Find(&configs).Error; err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, config := range configs {
		result[config.Key] = config.Value
	}

	return result, nil
}

// Watch 监听配置变化
func (m *Manager) Watch(key string, watcher ConfigWatcher) {
	m.watcherMutex.Lock()
	defer m.watcherMutex.Unlock()

	if m.watchers[key] == nil {
		m.watchers[key] = make([]ConfigWatcher, 0)
	}
	m.watchers[key] = append(m.watchers[key], watcher)

	logger.Debug("Added config watcher for key: %s", key)
}

// Unwatch 取消监听配置变化
func (m *Manager) Unwatch(key string, watcher ConfigWatcher) {
	m.watcherMutex.Lock()
	defer m.watcherMutex.Unlock()

	watchers := m.watchers[key]
	for i, w := range watchers {
		if w == watcher {
			m.watchers[key] = append(watchers[:i], watchers[i+1:]...)
			break
		}
	}

	logger.Debug("Removed config watcher for key: %s", key)
}

// getFromCache 从缓存获取
func (m *Manager) getFromCache(key string) (interface{}, bool) {
	m.cacheMutex.RLock()
	defer m.cacheMutex.RUnlock()

	item, exists := m.cache[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.ExpiresAt) {
		delete(m.cache, key)
		return nil, false
	}

	return item.Value, true
}

// setCache 设置缓存
func (m *Manager) setCache(key string, value interface{}) {
	m.cacheMutex.Lock()
	defer m.cacheMutex.Unlock()

	m.cache[key] = &CacheItem{
		Value:     value,
		ExpiresAt: time.Now().Add(m.config.CacheTTL),
	}
}

// deleteCache 删除缓存
func (m *Manager) deleteCache(key string) {
	m.cacheMutex.Lock()
	defer m.cacheMutex.Unlock()

	delete(m.cache, key)
}

// getFromRedis 从Redis获取
func (m *Manager) getFromRedis(key string) (interface{}, error) {
	redisKey := m.config.RedisPrefix + key
	value, err := m.redisClient.Get(context.Background(), redisKey).Result()
	if err != nil {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return value, nil // 如果不是JSON，返回原始字符串
	}

	return result, nil
}

// setRedis 设置Redis
func (m *Manager) setRedis(key string, value interface{}) {
	redisKey := m.config.RedisPrefix + key

	var data []byte
	var err error

	if str, ok := value.(string); ok {
		data = []byte(str)
	} else {
		data, err = json.Marshal(value)
		if err != nil {
			logger.Error("Failed to marshal config value for Redis: %v", err)
			return
		}
	}

	if err := m.redisClient.Set(context.Background(), redisKey, data, m.config.CacheTTL).Err(); err != nil {
		logger.Error("Failed to set config in Redis: %v", err)
	}
}

// deleteRedis 从Redis删除
func (m *Manager) deleteRedis(key string) {
	redisKey := m.config.RedisPrefix + key
	if err := m.redisClient.Del(context.Background(), redisKey).Err(); err != nil {
		logger.Error("Failed to delete config from Redis: %v", err)
	}
}

// getFromDB 从数据库获取
func (m *Manager) getFromDB(key string) (interface{}, error) {
	var config model.SystemConfig
	if err := m.db.Where("key = ?", key).First(&config).Error; err != nil {
		return nil, err
	}

	return config.Value, nil
}

// setDB 设置数据库
func (m *Manager) setDB(key string, value interface{}, description string) error {
	var config model.SystemConfig
	err := m.db.Where("key = ?", key).First(&config).Error

	if err == gorm.ErrRecordNotFound {
		// 创建新配置
		config = model.SystemConfig{
			Key:         key,
			Value:       fmt.Sprintf("%v", value),
			Description: description,
			Type:        m.inferConfigType(value),
		}
		return m.db.Create(&config).Error
	} else if err != nil {
		return err
	} else {
		// 更新现有配置
		config.Value = fmt.Sprintf("%v", value)
		if description != "" {
			config.Description = description
		}
		config.Type = m.inferConfigType(value)
		return m.db.Save(&config).Error
	}
}

// deleteDB 从数据库删除
func (m *Manager) deleteDB(key string) error {
	return m.db.Where("key = ?", key).Delete(&model.SystemConfig{}).Error
}

// inferConfigType 推断配置类型
func (m *Manager) inferConfigType(value interface{}) model.ConfigType {
	switch value.(type) {
	case bool:
		return model.ConfigTypeBoolean
	case int, int32, int64, float32, float64:
		return model.ConfigTypeNumber
	case map[string]interface{}, []interface{}:
		return model.ConfigTypeJSON
	default:
		return model.ConfigTypeString
	}
}

// notifyWatchers 通知监听器
func (m *Manager) notifyWatchers(key string, oldValue, newValue interface{}) {
	m.watcherMutex.RLock()
	watchers := m.watchers[key]
	m.watcherMutex.RUnlock()

	for _, watcher := range watchers {
		go func(w ConfigWatcher) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("Config watcher panic: %v", r)
				}
			}()
			w.OnConfigChanged(key, oldValue, newValue)
		}(watcher)
	}
}

// refreshCache 刷新缓存
func (m *Manager) refreshCache(ctx context.Context) {
	ticker := time.NewTicker(m.config.RefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.cleanExpiredCache()
		}
	}
}

// cleanExpiredCache 清理过期缓存
func (m *Manager) cleanExpiredCache() {
	m.cacheMutex.Lock()
	defer m.cacheMutex.Unlock()

	now := time.Now()
	for key, item := range m.cache {
		if now.After(item.ExpiresAt) {
			delete(m.cache, key)
		}
	}
}
