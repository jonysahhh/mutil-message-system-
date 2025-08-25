package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter 限流器接口
type RateLimiter interface {
	Allow(key string) bool
	Reset(key string)
	GetStats(key string) *RateLimitStats
}

// TokenBucketLimiter 令牌桶限流器
type TokenBucketLimiter struct {
	limiters map[string]*rate.Limiter
	mutex    sync.RWMutex
	rate     rate.Limit
	burst    int
	cleanup  time.Duration
}

// NewTokenBucketLimiter 创建令牌桶限流器
func NewTokenBucketLimiter(rps float64, burst int, cleanup time.Duration) *TokenBucketLimiter {
	limiter := &TokenBucketLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     rate.Limit(rps),
		burst:    burst,
		cleanup:  cleanup,
	}

	// 启动清理协程
	go limiter.cleanupRoutine()

	return limiter
}

// Allow 检查是否允许请求
func (l *TokenBucketLimiter) Allow(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	limiter, exists := l.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(l.rate, l.burst)
		l.limiters[key] = limiter
	}

	return limiter.Allow()
}

// Reset 重置限流器
func (l *TokenBucketLimiter) Reset(key string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	delete(l.limiters, key)
}

// GetStats 获取限流统计
func (l *TokenBucketLimiter) GetStats(key string) *RateLimitStats {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	limiter, exists := l.limiters[key]
	if !exists {
		return &RateLimitStats{
			Key:       key,
			Limit:     float64(l.rate),
			Remaining: float64(l.burst),
			ResetTime: time.Now().Add(time.Second),
		}
	}

	return &RateLimitStats{
		Key:       key,
		Limit:     float64(l.rate),
		Remaining: limiter.Tokens(),
		ResetTime: time.Now().Add(time.Second),
	}
}

// cleanupRoutine 清理过期的限流器
func (l *TokenBucketLimiter) cleanupRoutine() {
	ticker := time.NewTicker(l.cleanup)
	defer ticker.Stop()

	for range ticker.C {
		l.mutex.Lock()
		// 简单清理：删除所有限流器，让它们重新创建
		// 实际项目中可以实现更智能的清理策略
		if len(l.limiters) > 1000 {
			l.limiters = make(map[string]*rate.Limiter)
			logger.Debug("Cleaned up rate limiters")
		}
		l.mutex.Unlock()
	}
}

// RateLimitStats 限流统计
type RateLimitStats struct {
	Key       string    `json:"key"`
	Limit     float64   `json:"limit"`
	Remaining float64   `json:"remaining"`
	ResetTime time.Time `json:"reset_time"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RPS     float64       `json:"rps"`     // 每秒请求数
	Burst   int           `json:"burst"`   // 突发请求数
	Cleanup time.Duration `json:"cleanup"` // 清理间隔
	KeyFunc KeyFunc       `json:"-"`       // 键生成函数
}

// KeyFunc 键生成函数
type KeyFunc func(c *gin.Context) string

// IPKeyFunc IP地址键生成函数
func IPKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

// UserKeyFunc 用户键生成函数
func UserKeyFunc(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		return fmt.Sprintf("user:%v", userID)
	}
	return c.ClientIP()
}

// APIKeyFunc API密钥键生成函数
func APIKeyFunc(c *gin.Context) string {
	apiKey := c.GetHeader("X-API-Key")
	if apiKey != "" {
		return fmt.Sprintf("api:%s", apiKey)
	}
	return c.ClientIP()
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(config *RateLimitConfig) gin.HandlerFunc {
	if config == nil {
		config = &RateLimitConfig{
			RPS:     100,
			Burst:   200,
			Cleanup: 5 * time.Minute,
			KeyFunc: IPKeyFunc,
		}
	}

	limiter := NewTokenBucketLimiter(config.RPS, config.Burst, config.Cleanup)

	return func(c *gin.Context) {
		key := config.KeyFunc(c)

		if !limiter.Allow(key) {
			stats := limiter.GetStats(key)

			// 设置限流响应头
			c.Header("X-RateLimit-Limit", strconv.FormatFloat(stats.Limit, 'f', 0, 64))
			c.Header("X-RateLimit-Remaining", strconv.FormatFloat(stats.Remaining, 'f', 0, 64))
			c.Header("X-RateLimit-Reset", strconv.FormatInt(stats.ResetTime.Unix(), 10))

			logger.Warn("Rate limit exceeded for key: %s", key)

			c.JSON(http.StatusTooManyRequests, model.ErrorResponseWithCode(429, "Rate limit exceeded"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// GlobalRateLimitMiddleware 全局限流中间件
func GlobalRateLimitMiddleware(rps float64, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(rps), burst)

	return func(c *gin.Context) {
		if !limiter.Allow() {
			logger.Warn("Global rate limit exceeded from IP: %s", c.ClientIP())

			c.JSON(http.StatusTooManyRequests, model.ErrorResponseWithCode(429, "Global rate limit exceeded"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// APIRateLimitMiddleware API限流中间件
func APIRateLimitMiddleware() gin.HandlerFunc {
	// 不同API端点的限流配置
	configs := map[string]*RateLimitConfig{
		"/api/v1/messages": {
			RPS:     50,
			Burst:   100,
			Cleanup: 5 * time.Minute,
			KeyFunc: UserKeyFunc,
		},
		"/api/v1/messages/batch": {
			RPS:     10,
			Burst:   20,
			Cleanup: 5 * time.Minute,
			KeyFunc: UserKeyFunc,
		},
		"/api/v1/auth/login": {
			RPS:     5,
			Burst:   10,
			Cleanup: 5 * time.Minute,
			KeyFunc: IPKeyFunc,
		},
	}

	limiters := make(map[string]*TokenBucketLimiter)
	for path, config := range configs {
		limiters[path] = NewTokenBucketLimiter(config.RPS, config.Burst, config.Cleanup)
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		config, exists := configs[path]
		if !exists {
			c.Next()
			return
		}

		limiter := limiters[path]
		key := config.KeyFunc(c)

		if !limiter.Allow(key) {
			stats := limiter.GetStats(key)

			c.Header("X-RateLimit-Limit", strconv.FormatFloat(stats.Limit, 'f', 0, 64))
			c.Header("X-RateLimit-Remaining", strconv.FormatFloat(stats.Remaining, 'f', 0, 64))
			c.Header("X-RateLimit-Reset", strconv.FormatInt(stats.ResetTime.Unix(), 10))

			logger.Warn("API rate limit exceeded for %s from key: %s", path, key)

			c.JSON(http.StatusTooManyRequests, model.ErrorResponseWithCode(429, "API rate limit exceeded"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// DynamicRateLimitMiddleware 动态限流中间件
func DynamicRateLimitMiddleware(getRateLimit func(c *gin.Context) (float64, int)) gin.HandlerFunc {
	limiters := make(map[string]*rate.Limiter)
	var mutex sync.RWMutex

	return func(c *gin.Context) {
		key := c.ClientIP()
		rps, burst := getRateLimit(c)

		mutex.Lock()
		limiter, exists := limiters[key]
		if !exists || limiter.Limit() != rate.Limit(rps) {
			limiter = rate.NewLimiter(rate.Limit(rps), burst)
			limiters[key] = limiter
		}
		mutex.Unlock()

		if !limiter.Allow() {
			logger.Warn("Dynamic rate limit exceeded for key: %s (limit: %.1f rps)", key, rps)

			c.JSON(http.StatusTooManyRequests, model.ErrorResponseWithCode(429, "Rate limit exceeded"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetRateLimitStats 获取限流统计信息
func GetRateLimitStats(limiter RateLimiter, keys []string) map[string]*RateLimitStats {
	stats := make(map[string]*RateLimitStats)
	for _, key := range keys {
		stats[key] = limiter.GetStats(key)
	}
	return stats
}
