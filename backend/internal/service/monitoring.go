package service

import (
	"context"
	"runtime"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/pkg/monitoring"

	"gorm.io/gorm"
)

// MonitoringService 监控服务
type MonitoringService struct {
	collector     *monitoring.MetricsCollector
	alertManager  *monitoring.AlertManager
	db            *gorm.DB
	startTime     time.Time
}

// NewMonitoringService 创建监控服务
func NewMonitoringService(db *gorm.DB) *MonitoringService {
	// 创建指标收集器
	metricsConfig := &monitoring.MetricsConfig{
		Enabled:         true,
		CollectInterval: time.Minute,
		RetentionPeriod: 24 * time.Hour,
		MaxDataPoints:   1440,
	}
	collector := monitoring.NewMetricsCollector(metricsConfig)

	// 创建告警管理器
	alertConfig := &monitoring.AlertConfig{
		Enabled:         true,
		CheckInterval:   time.Minute,
		RetentionPeriod: 7 * 24 * time.Hour,
		MaxAlerts:       1000,
	}
	alertManager := monitoring.NewAlertManager(alertConfig, collector)

	service := &MonitoringService{
		collector:    collector,
		alertManager: alertManager,
		db:           db,
		startTime:    time.Now(),
	}

	// 注册系统指标
	service.registerSystemMetrics()

	// 设置默认告警规则
	service.setupDefaultAlertRules()

	return service
}

// Start 启动监控服务
func (s *MonitoringService) Start(ctx context.Context) error {
	// 启动指标收集
	go s.collector.StartCollection(ctx)

	// 启动告警监控
	go s.alertManager.StartMonitoring(ctx)

	// 启动系统指标收集
	go s.collectSystemMetrics(ctx)

	logger.Info("Monitoring service started")
	return nil
}

// GetMetrics 获取指标
func (s *MonitoringService) GetMetrics() map[string]*monitoring.Metric {
	return s.collector.GetAllMetrics()
}

// GetMetric 获取单个指标
func (s *MonitoringService) GetMetric(name string) (*monitoring.Metric, bool) {
	return s.collector.GetMetric(name)
}

// GetSystemMetrics 获取系统指标
func (s *MonitoringService) GetSystemMetrics() *monitoring.SystemMetrics {
	metrics := &monitoring.SystemMetrics{}

	// 消息指标
	if metric, exists := s.collector.GetMetric("messages_total"); exists {
		metrics.MessagesTotal = metric.Value
	}
	if metric, exists := s.collector.GetMetric("messages_success"); exists {
		metrics.MessagesSuccess = metric.Value
	}
	if metric, exists := s.collector.GetMetric("messages_failed"); exists {
		metrics.MessagesFailed = metric.Value
	}
	if metric, exists := s.collector.GetMetric("messages_pending"); exists {
		metrics.MessagesPending = metric.Value
	}
	if metric, exists := s.collector.GetMetric("messages_per_second"); exists {
		metrics.MessagesPerSecond = metric.Value
	}

	// 渠道指标
	if metric, exists := s.collector.GetMetric("channels_total"); exists {
		metrics.ChannelsTotal = metric.Value
	}
	if metric, exists := s.collector.GetMetric("channels_active"); exists {
		metrics.ChannelsActive = metric.Value
	}
	if metric, exists := s.collector.GetMetric("channels_healthy"); exists {
		metrics.ChannelsHealthy = metric.Value
	}

	// 队列指标
	if metric, exists := s.collector.GetMetric("queue_length"); exists {
		metrics.QueueLength = metric.Value
	}
	if metric, exists := s.collector.GetMetric("queue_processing"); exists {
		metrics.QueueProcessing = metric.Value
	}
	if metric, exists := s.collector.GetMetric("queue_workers"); exists {
		metrics.QueueWorkers = metric.Value
	}

	// 系统指标
	if metric, exists := s.collector.GetMetric("cpu_usage"); exists {
		metrics.CPUUsage = metric.Value
	}
	if metric, exists := s.collector.GetMetric("memory_usage"); exists {
		metrics.MemoryUsage = metric.Value
	}
	if metric, exists := s.collector.GetMetric("disk_usage"); exists {
		metrics.DiskUsage = metric.Value
	}

	metrics.Uptime = time.Since(s.startTime).Seconds()

	return metrics
}

// RecordMessageSent 记录消息发送
func (s *MonitoringService) RecordMessageSent(success bool, duration time.Duration, channelType string) {
	s.collector.IncrementCounter("messages_total", 1, map[string]string{"channel": channelType})
	
	if success {
		s.collector.IncrementCounter("messages_success", 1, map[string]string{"channel": channelType})
	} else {
		s.collector.IncrementCounter("messages_failed", 1, map[string]string{"channel": channelType})
	}

	s.collector.RecordHistogram("message_duration", duration.Seconds(), map[string]string{"channel": channelType})
}

// RecordQueueMetrics 记录队列指标
func (s *MonitoringService) RecordQueueMetrics(queueName string, length, processing int64) {
	labels := map[string]string{"queue": queueName}
	s.collector.SetGauge("queue_length", float64(length), labels)
	s.collector.SetGauge("queue_processing", float64(processing), labels)
}

// RecordChannelMetrics 记录渠道指标
func (s *MonitoringService) RecordChannelMetrics(channelID uint, channelType string, healthy bool) {
	labels := map[string]string{
		"channel_id":   string(rune(channelID)),
		"channel_type": channelType,
	}

	s.collector.SetGauge("channel_status", func() float64 {
		if healthy {
			return 1
		}
		return 0
	}(), labels)
}

// GetAlerts 获取告警
func (s *MonitoringService) GetAlerts() map[string]*monitoring.Alert {
	return s.alertManager.GetAllAlerts()
}

// GetActiveAlerts 获取活跃告警
func (s *MonitoringService) GetActiveAlerts() map[string]*monitoring.Alert {
	return s.alertManager.GetActiveAlerts()
}

// GetAlertRules 获取告警规则
func (s *MonitoringService) GetAlertRules() map[string]*monitoring.AlertRule {
	return s.alertManager.GetAllRules()
}

// AddAlertRule 添加告警规则
func (s *MonitoringService) AddAlertRule(rule *monitoring.AlertRule) {
	s.alertManager.AddRule(rule)
}

// RemoveAlertRule 移除告警规则
func (s *MonitoringService) RemoveAlertRule(ruleID string) {
	s.alertManager.RemoveRule(ruleID)
}

// SilenceAlert 静默告警
func (s *MonitoringService) SilenceAlert(alertID string, duration time.Duration) error {
	return s.alertManager.SilenceAlert(alertID, duration)
}

// GetAlertStats 获取告警统计
func (s *MonitoringService) GetAlertStats() *monitoring.AlertStats {
	return s.alertManager.GetAlertStats()
}

// registerSystemMetrics 注册系统指标
func (s *MonitoringService) registerSystemMetrics() {
	// 消息指标
	s.collector.RegisterMetric("messages_total", monitoring.MetricTypeCounter, "Total number of messages", nil)
	s.collector.RegisterMetric("messages_success", monitoring.MetricTypeCounter, "Number of successful messages", nil)
	s.collector.RegisterMetric("messages_failed", monitoring.MetricTypeCounter, "Number of failed messages", nil)
	s.collector.RegisterMetric("messages_pending", monitoring.MetricTypeGauge, "Number of pending messages", nil)
	s.collector.RegisterMetric("messages_per_second", monitoring.MetricTypeGauge, "Messages processed per second", nil)
	s.collector.RegisterMetric("message_duration", monitoring.MetricTypeHistogram, "Message processing duration", nil)

	// 渠道指标
	s.collector.RegisterMetric("channels_total", monitoring.MetricTypeGauge, "Total number of channels", nil)
	s.collector.RegisterMetric("channels_active", monitoring.MetricTypeGauge, "Number of active channels", nil)
	s.collector.RegisterMetric("channels_healthy", monitoring.MetricTypeGauge, "Number of healthy channels", nil)
	s.collector.RegisterMetric("channel_status", monitoring.MetricTypeGauge, "Channel health status", nil)

	// 队列指标
	s.collector.RegisterMetric("queue_length", monitoring.MetricTypeGauge, "Queue length", nil)
	s.collector.RegisterMetric("queue_processing", monitoring.MetricTypeGauge, "Messages being processed", nil)
	s.collector.RegisterMetric("queue_workers", monitoring.MetricTypeGauge, "Number of queue workers", nil)

	// 系统指标
	s.collector.RegisterMetric("cpu_usage", monitoring.MetricTypeGauge, "CPU usage percentage", nil)
	s.collector.RegisterMetric("memory_usage", monitoring.MetricTypeGauge, "Memory usage percentage", nil)
	s.collector.RegisterMetric("disk_usage", monitoring.MetricTypeGauge, "Disk usage percentage", nil)
	s.collector.RegisterMetric("goroutines", monitoring.MetricTypeGauge, "Number of goroutines", nil)

	logger.Info("Registered system metrics")
}

// setupDefaultAlertRules 设置默认告警规则
func (s *MonitoringService) setupDefaultAlertRules() {
	rules := []*monitoring.AlertRule{
		{
			ID:          "high_message_failure_rate",
			Name:        "High Message Failure Rate",
			Description: "Message failure rate is too high",
			MetricName:  "messages_failed",
			Condition:   monitoring.AlertConditionGreaterThan,
			Threshold:   100,
			Duration:    5 * time.Minute,
			Severity:    monitoring.AlertSeverityWarning,
			Enabled:     true,
		},
		{
			ID:          "queue_length_high",
			Name:        "Queue Length Too High",
			Description: "Message queue length is too high",
			MetricName:  "queue_length",
			Condition:   monitoring.AlertConditionGreaterThan,
			Threshold:   1000,
			Duration:    5 * time.Minute,
			Severity:    monitoring.AlertSeverityWarning,
			Enabled:     true,
		},
		{
			ID:          "high_cpu_usage",
			Name:        "High CPU Usage",
			Description: "CPU usage is too high",
			MetricName:  "cpu_usage",
			Condition:   monitoring.AlertConditionGreaterThan,
			Threshold:   80,
			Duration:    5 * time.Minute,
			Severity:    monitoring.AlertSeverityWarning,
			Enabled:     true,
		},
		{
			ID:          "high_memory_usage",
			Name:        "High Memory Usage",
			Description: "Memory usage is too high",
			MetricName:  "memory_usage",
			Condition:   monitoring.AlertConditionGreaterThan,
			Threshold:   85,
			Duration:    5 * time.Minute,
			Severity:    monitoring.AlertSeverityError,
			Enabled:     true,
		},
	}

	for _, rule := range rules {
		s.alertManager.AddRule(rule)
	}

	logger.Info("Setup default alert rules")
}

// collectSystemMetrics 收集系统指标
func (s *MonitoringService) collectSystemMetrics(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.updateSystemMetrics()
		}
	}
}

// updateSystemMetrics 更新系统指标
func (s *MonitoringService) updateSystemMetrics() {
	// 获取运行时统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 内存使用率（简化计算）
	memoryUsage := float64(m.Alloc) / float64(m.Sys) * 100
	s.collector.SetGauge("memory_usage", memoryUsage, nil)

	// Goroutine数量
	s.collector.SetGauge("goroutines", float64(runtime.NumGoroutine()), nil)

	// 这里可以添加更多系统指标的收集
	// 如CPU使用率、磁盘使用率等，需要使用第三方库或系统调用
}

// GetMetricsSummary 获取指标摘要
func (s *MonitoringService) GetMetricsSummary() *monitoring.MetricsSummary {
	return s.collector.GetMetricsSummary()
}
