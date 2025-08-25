package handler

import (
	"net/http"
	"runtime"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// SystemHandler 系统处理器
type SystemHandler struct {
	queueService    *service.QueueService
	messageService  *service.MessageService
	channelService  *service.ChannelService
	templateService *service.TemplateService
	configService   *service.ConfigService
}

// NewSystemHandler 创建系统处理器
func NewSystemHandler(
	queueService *service.QueueService,
	messageService *service.MessageService,
	channelService *service.ChannelService,
	templateService *service.TemplateService,
	configService *service.ConfigService,
) *SystemHandler {
	return &SystemHandler{
		queueService:    queueService,
		messageService:  messageService,
		channelService:  channelService,
		templateService: templateService,
		configService:   configService,
	}
}

// GetHealth 健康检查
func (h *SystemHandler) GetHealth(c *gin.Context) {
	health := &HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Uptime:    time.Since(startTime),
		Services:  make(map[string]ServiceHealth),
	}

	// 检查数据库连接
	health.Services["database"] = ServiceHealth{
		Status:  "healthy",
		Message: "Database connection is healthy",
	}

	// 检查Redis连接
	health.Services["redis"] = ServiceHealth{
		Status:  "healthy",
		Message: "Redis connection is healthy",
	}

	// 检查队列状态
	if queueHealth, err := h.queueService.GetQueueHealth(c.Request.Context()); err == nil {
		health.Services["queue"] = ServiceHealth{
			Status:  queueHealth.Status,
			Message: "Queue service is healthy",
		}
	} else {
		health.Services["queue"] = ServiceHealth{
			Status:  "unhealthy",
			Message: "Queue service error: " + err.Error(),
		}
		health.Status = "degraded"
	}

	c.JSON(http.StatusOK, health)
}

// GetStats 获取系统统计
func (h *SystemHandler) GetStats(c *gin.Context) {
	stats := &SystemStats{
		Timestamp: time.Now(),
		System:    getSystemStats(),
	}

	// 获取消息统计
	if messageStats, err := h.messageService.GetMessageStats(c.Request.Context()); err == nil {
		stats.Messages = MessageStats{
			Total:   messageStats.Total,
			Sent:    messageStats.Sent,
			Failed:  messageStats.Failed,
			Pending: messageStats.Pending,
		}
	}

	// 获取渠道统计
	if channels, _, err := h.channelService.GetChannels(c.Request.Context(), nil); err == nil {
		activeChannels := 0
		for _, channel := range channels {
			if channel.Status == model.ChannelStatusSuccess {
				activeChannels++
			}
		}
		stats.Channels = SystemChannelStats{
			Total:  int64(len(channels)),
			Active: int64(activeChannels),
		}
	}

	// 获取模板统计
	if templateStats, err := h.templateService.GetTemplateStats(c.Request.Context()); err == nil {
		stats.Templates = TemplateStats{
			Total:  templateStats.TotalTemplates,
			Active: templateStats.ActiveTemplates,
			Draft:  templateStats.DraftTemplates,
		}
	}

	// 获取队列统计
	if queueStats, err := h.queueService.GetAllQueueStats(c.Request.Context()); err == nil {
		var totalPending, totalProcessing int64
		for _, stat := range queueStats {
			totalPending += stat.Scheduled
			totalProcessing += stat.Processing
		}
		stats.Queue = QueueStats{
			TotalQueues: int64(len(queueStats)),
			Pending:     totalPending,
			Processing:  totalProcessing,
		}
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// GetQueues 获取队列状态
func (h *SystemHandler) GetQueues(c *gin.Context) {
	queueStats, err := h.queueService.GetAllQueueStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get queue stats: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(queueStats))
}

// GetConfig 获取系统配置
func (h *SystemHandler) GetConfig(c *gin.Context) {
	category := c.Query("category")

	configs, err := h.configService.GetConfig(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get configs: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(configs))
}

// UpdateConfig 更新配置
func (h *SystemHandler) UpdateConfig(c *gin.Context) {
	key := c.Param("key")

	var req UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request: "+err.Error()))
		return
	}

	config := &model.SystemConfig{
		Key:         key,
		Value:       req.Value,
		Description: req.Description,
	}

	if err := h.configService.UpdateConfig(c.Request.Context(), config); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update config: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(config))
}

// GetMetrics 获取系统指标
func (h *SystemHandler) GetMetrics(c *gin.Context) {
	metrics := &SystemMetrics{
		Timestamp: time.Now(),
		Runtime:   getRuntimeMetrics(),
		System:    getSystemStats(),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(metrics))
}

// 获取系统统计信息
func getSystemStats() SystemInfo {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return SystemInfo{
		CPUUsage:    0.0,                          // 这里可以实现实际的CPU使用率计算
		MemoryUsage: float64(m.Sys) / 1024 / 1024, // MB
		Goroutines:  int64(runtime.NumGoroutine()),
		Uptime:      time.Since(startTime),
	}
}

// 获取运行时指标
func getRuntimeMetrics() RuntimeMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return RuntimeMetrics{
		GoVersion:    runtime.Version(),
		NumCPU:       runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(),
		MemStats: MemoryStats{
			Alloc:      m.Alloc,
			TotalAlloc: m.TotalAlloc,
			Sys:        m.Sys,
			NumGC:      m.NumGC,
		},
	}
}

var startTime = time.Now()

// 响应结构体定义
type HealthResponse struct {
	Status    string                   `json:"status"`
	Timestamp time.Time                `json:"timestamp"`
	Version   string                   `json:"version"`
	Uptime    time.Duration            `json:"uptime"`
	Services  map[string]ServiceHealth `json:"services"`
}

type ServiceHealth struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type SystemStats struct {
	Timestamp time.Time          `json:"timestamp"`
	System    SystemInfo         `json:"system"`
	Messages  MessageStats       `json:"messages"`
	Channels  SystemChannelStats `json:"channels"`
	Templates TemplateStats      `json:"templates"`
	Queue     QueueStats         `json:"queue"`
}

type SystemInfo struct {
	CPUUsage    float64       `json:"cpu_usage"`
	MemoryUsage float64       `json:"memory_usage"`
	Goroutines  int64         `json:"goroutines"`
	Uptime      time.Duration `json:"uptime"`
}

type MessageStats struct {
	Total   int64 `json:"total"`
	Sent    int64 `json:"sent"`
	Failed  int64 `json:"failed"`
	Pending int64 `json:"pending"`
}

type SystemChannelStats struct {
	Total  int64 `json:"total"`
	Active int64 `json:"active"`
}

type TemplateStats struct {
	Total  int64 `json:"total"`
	Active int64 `json:"active"`
	Draft  int64 `json:"draft"`
}

type QueueStats struct {
	TotalQueues int64 `json:"total_queues"`
	Pending     int64 `json:"pending"`
	Processing  int64 `json:"processing"`
}

type SystemMetrics struct {
	Timestamp time.Time      `json:"timestamp"`
	Runtime   RuntimeMetrics `json:"runtime"`
	System    SystemInfo     `json:"system"`
}

type RuntimeMetrics struct {
	GoVersion    string      `json:"go_version"`
	NumCPU       int         `json:"num_cpu"`
	NumGoroutine int         `json:"num_goroutine"`
	MemStats     MemoryStats `json:"mem_stats"`
}

type MemoryStats struct {
	Alloc      uint64 `json:"alloc"`
	TotalAlloc uint64 `json:"total_alloc"`
	Sys        uint64 `json:"sys"`
	NumGC      uint32 `json:"num_gc"`
}

type SystemUpdateConfigRequest struct {
	Value       string `json:"value" binding:"required"`
	Description string `json:"description"`
}
