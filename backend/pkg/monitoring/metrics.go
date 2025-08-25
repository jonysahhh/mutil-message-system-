package monitoring

import (
	"context"
	"sync"
	"time"

	"multi-message-system/internal/logger"
)

// MetricsCollector 指标收集器
type MetricsCollector struct {
	metrics map[string]*Metric
	mutex   sync.RWMutex
	config  *MetricsConfig
}

// MetricsConfig 指标配置
type MetricsConfig struct {
	Enabled        bool          `json:"enabled"`
	CollectInterval time.Duration `json:"collect_interval"`
	RetentionPeriod time.Duration `json:"retention_period"`
	MaxDataPoints   int           `json:"max_data_points"`
}

// Metric 指标
type Metric struct {
	Name        string                 `json:"name"`
	Type        MetricType             `json:"type"`
	Description string                 `json:"description"`
	Labels      map[string]string      `json:"labels"`
	Value       float64                `json:"value"`
	Timestamp   time.Time              `json:"timestamp"`
	History     []MetricDataPoint      `json:"history"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// MetricType 指标类型
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// MetricDataPoint 指标数据点
type MetricDataPoint struct {
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

// NewMetricsCollector 创建指标收集器
func NewMetricsCollector(config *MetricsConfig) *MetricsCollector {
	if config == nil {
		config = &MetricsConfig{
			Enabled:         true,
			CollectInterval: time.Minute,
			RetentionPeriod: 24 * time.Hour,
			MaxDataPoints:   1440, // 24小时，每分钟一个点
		}
	}

	return &MetricsCollector{
		metrics: make(map[string]*Metric),
		config:  config,
	}
}

// RegisterMetric 注册指标
func (mc *MetricsCollector) RegisterMetric(name string, metricType MetricType, description string, labels map[string]string) {
	if !mc.config.Enabled {
		return
	}

	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.metrics[name] = &Metric{
		Name:        name,
		Type:        metricType,
		Description: description,
		Labels:      labels,
		Value:       0,
		Timestamp:   time.Now(),
		History:     make([]MetricDataPoint, 0),
		Metadata:    make(map[string]interface{}),
	}

	logger.Debug("Registered metric: %s (%s)", name, metricType)
}

// SetGauge 设置仪表盘指标值
func (mc *MetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	if !mc.config.Enabled {
		return
	}

	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	metric, exists := mc.metrics[name]
	if !exists {
		mc.metrics[name] = &Metric{
			Name:      name,
			Type:      MetricTypeGauge,
			Labels:    labels,
			History:   make([]MetricDataPoint, 0),
			Metadata:  make(map[string]interface{}),
		}
		metric = mc.metrics[name]
	}

	metric.Value = value
	metric.Timestamp = time.Now()
	mc.addDataPoint(metric, value)
}

// IncrementCounter 增加计数器指标
func (mc *MetricsCollector) IncrementCounter(name string, delta float64, labels map[string]string) {
	if !mc.config.Enabled {
		return
	}

	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	metric, exists := mc.metrics[name]
	if !exists {
		mc.metrics[name] = &Metric{
			Name:      name,
			Type:      MetricTypeCounter,
			Labels:    labels,
			Value:     0,
			History:   make([]MetricDataPoint, 0),
			Metadata:  make(map[string]interface{}),
		}
		metric = mc.metrics[name]
	}

	metric.Value += delta
	metric.Timestamp = time.Now()
	mc.addDataPoint(metric, metric.Value)
}

// RecordHistogram 记录直方图指标
func (mc *MetricsCollector) RecordHistogram(name string, value float64, labels map[string]string) {
	if !mc.config.Enabled {
		return
	}

	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	metric, exists := mc.metrics[name]
	if !exists {
		mc.metrics[name] = &Metric{
			Name:      name,
			Type:      MetricTypeHistogram,
			Labels:    labels,
			History:   make([]MetricDataPoint, 0),
			Metadata:  make(map[string]interface{}),
		}
		metric = mc.metrics[name]
	}

	// 更新直方图统计
	if metric.Metadata["count"] == nil {
		metric.Metadata["count"] = 0.0
		metric.Metadata["sum"] = 0.0
		metric.Metadata["min"] = value
		metric.Metadata["max"] = value
	}

	count := metric.Metadata["count"].(float64)
	sum := metric.Metadata["sum"].(float64)
	min := metric.Metadata["min"].(float64)
	max := metric.Metadata["max"].(float64)

	count++
	sum += value
	if value < min {
		min = value
	}
	if value > max {
		max = value
	}

	metric.Metadata["count"] = count
	metric.Metadata["sum"] = sum
	metric.Metadata["min"] = min
	metric.Metadata["max"] = max
	metric.Metadata["avg"] = sum / count

	metric.Value = sum / count // 平均值作为主要值
	metric.Timestamp = time.Now()
	mc.addDataPoint(metric, value)
}

// GetMetric 获取指标
func (mc *MetricsCollector) GetMetric(name string) (*Metric, bool) {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metric, exists := mc.metrics[name]
	if !exists {
		return nil, false
	}

	// 返回副本
	metricCopy := *metric
	metricCopy.History = make([]MetricDataPoint, len(metric.History))
	copy(metricCopy.History, metric.History)

	return &metricCopy, true
}

// GetAllMetrics 获取所有指标
func (mc *MetricsCollector) GetAllMetrics() map[string]*Metric {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	result := make(map[string]*Metric)
	for name, metric := range mc.metrics {
		metricCopy := *metric
		metricCopy.History = make([]MetricDataPoint, len(metric.History))
		copy(metricCopy.History, metric.History)
		result[name] = &metricCopy
	}

	return result
}

// GetMetricsByType 根据类型获取指标
func (mc *MetricsCollector) GetMetricsByType(metricType MetricType) map[string]*Metric {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	result := make(map[string]*Metric)
	for name, metric := range mc.metrics {
		if metric.Type == metricType {
			metricCopy := *metric
			metricCopy.History = make([]MetricDataPoint, len(metric.History))
			copy(metricCopy.History, metric.History)
			result[name] = &metricCopy
		}
	}

	return result
}

// ClearMetrics 清空指标
func (mc *MetricsCollector) ClearMetrics() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.metrics = make(map[string]*Metric)
	logger.Info("Cleared all metrics")
}

// StartCollection 开始收集指标
func (mc *MetricsCollector) StartCollection(ctx context.Context) {
	if !mc.config.Enabled {
		return
	}

	ticker := time.NewTicker(mc.config.CollectInterval)
	defer ticker.Stop()

	logger.Info("Started metrics collection with interval: %v", mc.config.CollectInterval)

	for {
		select {
		case <-ctx.Done():
			logger.Info("Stopped metrics collection")
			return
		case <-ticker.C:
			mc.cleanupOldData()
		}
	}
}

// addDataPoint 添加数据点
func (mc *MetricsCollector) addDataPoint(metric *Metric, value float64) {
	dataPoint := MetricDataPoint{
		Value:     value,
		Timestamp: time.Now(),
	}

	metric.History = append(metric.History, dataPoint)

	// 限制历史数据点数量
	if len(metric.History) > mc.config.MaxDataPoints {
		metric.History = metric.History[1:]
	}
}

// cleanupOldData 清理过期数据
func (mc *MetricsCollector) cleanupOldData() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	cutoff := time.Now().Add(-mc.config.RetentionPeriod)
	cleaned := 0

	for _, metric := range mc.metrics {
		originalLen := len(metric.History)
		
		// 移除过期的数据点
		var newHistory []MetricDataPoint
		for _, point := range metric.History {
			if point.Timestamp.After(cutoff) {
				newHistory = append(newHistory, point)
			}
		}
		
		metric.History = newHistory
		cleaned += originalLen - len(newHistory)
	}

	if cleaned > 0 {
		logger.Debug("Cleaned up %d old metric data points", cleaned)
	}
}

// GetMetricsSummary 获取指标摘要
func (mc *MetricsCollector) GetMetricsSummary() *MetricsSummary {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	summary := &MetricsSummary{
		TotalMetrics: len(mc.metrics),
		MetricTypes:  make(map[MetricType]int),
		LastUpdated:  time.Now(),
	}

	for _, metric := range mc.metrics {
		summary.MetricTypes[metric.Type]++
		if metric.Timestamp.After(summary.LastUpdated) {
			summary.LastUpdated = metric.Timestamp
		}
	}

	return summary
}

// MetricsSummary 指标摘要
type MetricsSummary struct {
	TotalMetrics int                    `json:"total_metrics"`
	MetricTypes  map[MetricType]int     `json:"metric_types"`
	LastUpdated  time.Time              `json:"last_updated"`
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	// 消息指标
	MessagesTotal     float64 `json:"messages_total"`
	MessagesSuccess   float64 `json:"messages_success"`
	MessagesFailed    float64 `json:"messages_failed"`
	MessagesPending   float64 `json:"messages_pending"`
	MessagesPerSecond float64 `json:"messages_per_second"`

	// 渠道指标
	ChannelsTotal   float64 `json:"channels_total"`
	ChannelsActive  float64 `json:"channels_active"`
	ChannelsHealthy float64 `json:"channels_healthy"`

	// 队列指标
	QueueLength     float64 `json:"queue_length"`
	QueueProcessing float64 `json:"queue_processing"`
	QueueWorkers    float64 `json:"queue_workers"`

	// 系统指标
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
	DiskUsage   float64 `json:"disk_usage"`
	Uptime      float64 `json:"uptime"`
}
