package handler

import (
	"net/http"
	"strconv"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// StatsHandler 统计处理器
type StatsHandler struct {
	messageService  *service.MessageService
	channelService  *service.ChannelService
	templateService *service.TemplateService
	userService     *service.UserService
	queueService    *service.QueueService
}

// NewStatsHandler 创建统计处理器
func NewStatsHandler(
	messageService *service.MessageService,
	channelService *service.ChannelService,
	templateService *service.TemplateService,
	userService *service.UserService,
	queueService *service.QueueService,
) *StatsHandler {
	return &StatsHandler{
		messageService:  messageService,
		channelService:  channelService,
		templateService: templateService,
		userService:     userService,
		queueService:    queueService,
	}
}

// GetOverviewStats 获取概览统计
func (h *StatsHandler) GetOverviewStats(c *gin.Context) {
	stats := &OverviewStats{
		Timestamp: time.Now(),
	}

	// 获取消息统计
	if messageStats, err := h.messageService.GetMessageStats(c.Request.Context()); err == nil {
		stats.Messages = MessageOverview{
			Total:       messageStats.Total,
			Sent:        messageStats.Sent,
			Failed:      messageStats.Failed,
			Pending:     messageStats.Pending,
			SuccessRate: calculateSuccessRate(messageStats.Sent, messageStats.Total),
		}
	}

	// 获取渠道统计
	if channels, _, err := h.channelService.GetChannels(c.Request.Context(), nil); err == nil {
		activeChannels := 0
		for _, channel := range channels {
			if channel.Status == model.ChannelStatusUnknown {
				activeChannels++
			}
		}
		stats.Channels = ChannelOverview{
			Total:  len(channels),
			Active: activeChannels,
		}
	}

	// 获取模板统计
	if templateStats, err := h.templateService.GetTemplateStats(c.Request.Context()); err == nil {
		stats.Templates = TemplateOverview{
			Total:  int(templateStats.TotalTemplates),
			Active: int(templateStats.ActiveTemplates),
			Draft:  int(templateStats.DraftTemplates),
		}
	}

	// 获取用户统计
	if users, total, err := h.userService.GetUsers(c.Request.Context(), &service.UserFilter{Page: 1, Size: 1}); err == nil {
		activeUsers := 0
		if len(users) > 0 {
			// 这里可以添加活跃用户的计算逻辑
			activeUsers = int(total)
		}
		stats.Users = UserOverview{
			Total:  int(total),
			Active: activeUsers,
		}
	}

	// 获取队列统计
	if queueStats, err := h.queueService.GetAllQueueStats(c.Request.Context()); err == nil {
		var totalPending, totalProcessing int64
		for _, stat := range queueStats {
			totalPending += stat.Scheduled
			totalProcessing += stat.Processing
		}
		stats.Queue = QueueOverview{
			TotalQueues: len(queueStats),
			Pending:     int(totalPending),
			Processing:  int(totalProcessing),
		}
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// GetMessageStats 获取消息统计
func (h *StatsHandler) GetMessageStats(c *gin.Context) {
	// 获取时间范围参数
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")
	groupBy := c.DefaultQuery("group_by", "day") // day, hour, month

	var startTime, endTime time.Time
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid start_time format"))
			return
		}
	} else {
		startTime = time.Now().AddDate(0, 0, -7) // 默认最近7天
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid end_time format"))
			return
		}
	} else {
		endTime = time.Now()
	}

	// 这里可以实现实际的统计查询
	// 暂时返回模拟数据
	stats := generateMessageStatsData(startTime, endTime, groupBy)

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// GetChannelStats 获取渠道统计
func (h *StatsHandler) GetChannelStats(c *gin.Context) {
	channelIDStr := c.Param("id")
	if channelIDStr != "" {
		// 获取特定渠道的统计
		channelID, err := strconv.ParseUint(channelIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid channel ID"))
			return
		}

		// 这里可以实现获取特定渠道统计的逻辑
		stats := &ChannelStats{
			ChannelID:       uint(channelID),
			TotalMessages:   1000,
			SuccessMessages: 950,
			FailedMessages:  50,
			SuccessRate:     95.0,
			AvgResponseTime: 1.5,
		}

		c.JSON(http.StatusOK, model.SuccessResponse(stats))
	} else {
		// 获取所有渠道的统计
		channels, _, err := h.channelService.GetChannels(c.Request.Context(), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get channels: "+err.Error()))
			return
		}

		var allStats []ChannelStats
		for _, channel := range channels {
			stats := ChannelStats{
				ChannelID:       channel.ID,
				ChannelName:     channel.Name,
				ChannelType:     string(channel.Type),
				TotalMessages:   100,
				SuccessMessages: 95,
				FailedMessages:  5,
				SuccessRate:     95.0,
				AvgResponseTime: 1.2,
			}
			allStats = append(allStats, stats)
		}

		c.JSON(http.StatusOK, model.SuccessResponse(allStats))
	}
}

// GetTrendStats 获取趋势统计
func (h *StatsHandler) GetTrendStats(c *gin.Context) {
	metric := c.DefaultQuery("metric", "messages") // messages, success_rate, response_time
	period := c.DefaultQuery("period", "7d")       // 1d, 7d, 30d, 90d

	// 这里可以实现实际的趋势统计查询
	// 暂时返回模拟数据
	trends := generateTrendData(metric, period)

	c.JSON(http.StatusOK, model.SuccessResponse(trends))
}

// GetTopStats 获取排行统计
func (h *StatsHandler) GetTopStats(c *gin.Context) {
	category := c.DefaultQuery("category", "channels") // channels, sources, recipients
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// 这里可以实现实际的排行统计查询
	// 暂时返回模拟数据
	topStats := generateTopStatsData(category, limit)

	c.JSON(http.StatusOK, model.SuccessResponse(topStats))
}

// 辅助函数
func calculateSuccessRate(success, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(success) / float64(total) * 100
}

func generateMessageStatsData(startTime, endTime time.Time, groupBy string) *MessageStatsData {
	// 生成模拟的消息统计数据
	return &MessageStatsData{
		StartTime: startTime,
		EndTime:   endTime,
		GroupBy:   groupBy,
		Data: []MessageStatsPoint{
			{
				Timestamp: startTime,
				Total:     100,
				Sent:      95,
				Failed:    5,
				Pending:   0,
			},
			{
				Timestamp: startTime.Add(24 * time.Hour),
				Total:     120,
				Sent:      115,
				Failed:    5,
				Pending:   0,
			},
		},
	}
}

func generateTrendData(metric, period string) *TrendData {
	// 生成模拟的趋势数据
	return &TrendData{
		Metric: metric,
		Period: period,
		Points: []TrendPoint{
			{Timestamp: time.Now().Add(-24 * time.Hour), Value: 100},
			{Timestamp: time.Now(), Value: 120},
		},
	}
}

func generateTopStatsData(category string, limit int) *TopStatsData {
	// 生成模拟的排行数据
	return &TopStatsData{
		Category: category,
		Items: []TopStatsItem{
			{Name: "Email Channel", Value: 1000, Percentage: 60.0},
			{Name: "SMS Channel", Value: 500, Percentage: 30.0},
			{Name: "Push Channel", Value: 167, Percentage: 10.0},
		},
	}
}

// 响应结构体
type OverviewStats struct {
	Timestamp time.Time        `json:"timestamp"`
	Messages  MessageOverview  `json:"messages"`
	Channels  ChannelOverview  `json:"channels"`
	Templates TemplateOverview `json:"templates"`
	Users     UserOverview     `json:"users"`
	Queue     QueueOverview    `json:"queue"`
}

type MessageOverview struct {
	Total       int64   `json:"total"`
	Sent        int64   `json:"sent"`
	Failed      int64   `json:"failed"`
	Pending     int64   `json:"pending"`
	SuccessRate float64 `json:"success_rate"`
}

type ChannelOverview struct {
	Total  int `json:"total"`
	Active int `json:"active"`
}

type TemplateOverview struct {
	Total  int `json:"total"`
	Active int `json:"active"`
	Draft  int `json:"draft"`
}

type UserOverview struct {
	Total  int `json:"total"`
	Active int `json:"active"`
}

type QueueOverview struct {
	TotalQueues int `json:"total_queues"`
	Pending     int `json:"pending"`
	Processing  int `json:"processing"`
}

type ChannelStats struct {
	ChannelID       uint    `json:"channel_id"`
	ChannelName     string  `json:"channel_name,omitempty"`
	ChannelType     string  `json:"channel_type,omitempty"`
	TotalMessages   int64   `json:"total_messages"`
	SuccessMessages int64   `json:"success_messages"`
	FailedMessages  int64   `json:"failed_messages"`
	SuccessRate     float64 `json:"success_rate"`
	AvgResponseTime float64 `json:"avg_response_time"`
}

type MessageStatsData struct {
	StartTime time.Time           `json:"start_time"`
	EndTime   time.Time           `json:"end_time"`
	GroupBy   string              `json:"group_by"`
	Data      []MessageStatsPoint `json:"data"`
}

type MessageStatsPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Total     int64     `json:"total"`
	Sent      int64     `json:"sent"`
	Failed    int64     `json:"failed"`
	Pending   int64     `json:"pending"`
}

type TrendData struct {
	Metric string       `json:"metric"`
	Period string       `json:"period"`
	Points []TrendPoint `json:"points"`
}

type TrendPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

type TopStatsData struct {
	Category string         `json:"category"`
	Items    []TopStatsItem `json:"list"`
}

type TopStatsItem struct {
	Name       string  `json:"name"`
	Value      int64   `json:"value"`
	Percentage float64 `json:"percentage"`
}
