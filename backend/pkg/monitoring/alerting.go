package monitoring

import (
	"context"
	"fmt"
	"sync"
	"time"

	"multi-message-system/internal/logger"
)

// AlertManager 告警管理器
type AlertManager struct {
	rules       map[string]*AlertRule
	alerts      map[string]*Alert
	mutex       sync.RWMutex
	config      *AlertConfig
	notifiers   []AlertNotifier
	collector   *MetricsCollector
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled         bool          `json:"enabled"`
	CheckInterval   time.Duration `json:"check_interval"`
	RetentionPeriod time.Duration `json:"retention_period"`
	MaxAlerts       int           `json:"max_alerts"`
}

// AlertRule 告警规则
type AlertRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	MetricName  string            `json:"metric_name"`
	Condition   AlertCondition    `json:"condition"`
	Threshold   float64           `json:"threshold"`
	Duration    time.Duration     `json:"duration"`
	Severity    AlertSeverity     `json:"severity"`
	Labels      map[string]string `json:"labels"`
	Enabled     bool              `json:"enabled"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// AlertCondition 告警条件
type AlertCondition string

const (
	AlertConditionGreaterThan    AlertCondition = "gt"
	AlertConditionLessThan       AlertCondition = "lt"
	AlertConditionEqual          AlertCondition = "eq"
	AlertConditionNotEqual       AlertCondition = "ne"
	AlertConditionGreaterOrEqual AlertCondition = "gte"
	AlertConditionLessOrEqual    AlertCondition = "lte"
)

// AlertSeverity 告警严重程度
type AlertSeverity string

const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityError    AlertSeverity = "error"
	AlertSeverityCritical AlertSeverity = "critical"
)

// Alert 告警
type Alert struct {
	ID          string                 `json:"id"`
	RuleID      string                 `json:"rule_id"`
	RuleName    string                 `json:"rule_name"`
	MetricName  string                 `json:"metric_name"`
	Severity    AlertSeverity          `json:"severity"`
	Status      AlertStatus            `json:"status"`
	Message     string                 `json:"message"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	Labels      map[string]string      `json:"labels"`
	Metadata    map[string]interface{} `json:"metadata"`
	StartTime   time.Time              `json:"start_time"`
	EndTime     *time.Time             `json:"end_time,omitempty"`
	LastSent    *time.Time             `json:"last_sent,omitempty"`
	SendCount   int                    `json:"send_count"`
}

// AlertStatus 告警状态
type AlertStatus string

const (
	AlertStatusFiring   AlertStatus = "firing"
	AlertStatusResolved AlertStatus = "resolved"
	AlertStatusSilenced AlertStatus = "silenced"
)

// AlertNotifier 告警通知器接口
type AlertNotifier interface {
	SendAlert(ctx context.Context, alert *Alert) error
	GetType() string
}

// NewAlertManager 创建告警管理器
func NewAlertManager(config *AlertConfig, collector *MetricsCollector) *AlertManager {
	if config == nil {
		config = &AlertConfig{
			Enabled:         true,
			CheckInterval:   time.Minute,
			RetentionPeriod: 7 * 24 * time.Hour, // 7天
			MaxAlerts:       1000,
		}
	}

	return &AlertManager{
		rules:     make(map[string]*AlertRule),
		alerts:    make(map[string]*Alert),
		config:    config,
		notifiers: make([]AlertNotifier, 0),
		collector: collector,
	}
}

// AddRule 添加告警规则
func (am *AlertManager) AddRule(rule *AlertRule) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()
	am.rules[rule.ID] = rule

	logger.Info("Added alert rule: %s", rule.Name)
}

// RemoveRule 移除告警规则
func (am *AlertManager) RemoveRule(ruleID string) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	if rule, exists := am.rules[ruleID]; exists {
		delete(am.rules, ruleID)
		logger.Info("Removed alert rule: %s", rule.Name)
	}
}

// UpdateRule 更新告警规则
func (am *AlertManager) UpdateRule(rule *AlertRule) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	if _, exists := am.rules[rule.ID]; exists {
		rule.UpdatedAt = time.Now()
		am.rules[rule.ID] = rule
		logger.Info("Updated alert rule: %s", rule.Name)
	}
}

// GetRule 获取告警规则
func (am *AlertManager) GetRule(ruleID string) (*AlertRule, bool) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	rule, exists := am.rules[ruleID]
	if !exists {
		return nil, false
	}

	// 返回副本
	ruleCopy := *rule
	return &ruleCopy, true
}

// GetAllRules 获取所有告警规则
func (am *AlertManager) GetAllRules() map[string]*AlertRule {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	result := make(map[string]*AlertRule)
	for id, rule := range am.rules {
		ruleCopy := *rule
		result[id] = &ruleCopy
	}

	return result
}

// AddNotifier 添加告警通知器
func (am *AlertManager) AddNotifier(notifier AlertNotifier) {
	am.notifiers = append(am.notifiers, notifier)
	logger.Info("Added alert notifier: %s", notifier.GetType())
}

// StartMonitoring 开始监控
func (am *AlertManager) StartMonitoring(ctx context.Context) {
	if !am.config.Enabled {
		return
	}

	ticker := time.NewTicker(am.config.CheckInterval)
	defer ticker.Stop()

	logger.Info("Started alert monitoring with interval: %v", am.config.CheckInterval)

	for {
		select {
		case <-ctx.Done():
			logger.Info("Stopped alert monitoring")
			return
		case <-ticker.C:
			am.checkRules(ctx)
			am.cleanupOldAlerts()
		}
	}
}

// checkRules 检查告警规则
func (am *AlertManager) checkRules(ctx context.Context) {
	am.mutex.RLock()
	rules := make([]*AlertRule, 0, len(am.rules))
	for _, rule := range am.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	am.mutex.RUnlock()

	for _, rule := range rules {
		am.evaluateRule(ctx, rule)
	}
}

// evaluateRule 评估告警规则
func (am *AlertManager) evaluateRule(ctx context.Context, rule *AlertRule) {
	// 获取指标
	metric, exists := am.collector.GetMetric(rule.MetricName)
	if !exists {
		return
	}

	// 检查条件
	triggered := am.checkCondition(metric.Value, rule.Condition, rule.Threshold)
	alertID := fmt.Sprintf("%s_%s", rule.ID, rule.MetricName)

	am.mutex.Lock()
	defer am.mutex.Unlock()

	existingAlert, alertExists := am.alerts[alertID]

	if triggered {
		if !alertExists {
			// 创建新告警
			alert := &Alert{
				ID:         alertID,
				RuleID:     rule.ID,
				RuleName:   rule.Name,
				MetricName: rule.MetricName,
				Severity:   rule.Severity,
				Status:     AlertStatusFiring,
				Message:    am.generateAlertMessage(rule, metric.Value),
				Value:      metric.Value,
				Threshold:  rule.Threshold,
				Labels:     rule.Labels,
				Metadata:   make(map[string]interface{}),
				StartTime:  time.Now(),
				SendCount:  0,
			}

			am.alerts[alertID] = alert
			logger.Warn("Alert triggered: %s", alert.Message)

			// 发送告警通知
			go am.sendAlert(ctx, alert)

		} else if existingAlert.Status == AlertStatusResolved {
			// 重新触发已解决的告警
			existingAlert.Status = AlertStatusFiring
			existingAlert.Value = metric.Value
			existingAlert.EndTime = nil
			existingAlert.Message = am.generateAlertMessage(rule, metric.Value)

			logger.Warn("Alert re-triggered: %s", existingAlert.Message)

			// 发送告警通知
			go am.sendAlert(ctx, existingAlert)
		}
	} else {
		if alertExists && existingAlert.Status == AlertStatusFiring {
			// 解决告警
			now := time.Now()
			existingAlert.Status = AlertStatusResolved
			existingAlert.EndTime = &now
			existingAlert.Value = metric.Value

			logger.Info("Alert resolved: %s", existingAlert.RuleName)

			// 发送解决通知
			go am.sendAlert(ctx, existingAlert)
		}
	}
}

// checkCondition 检查条件
func (am *AlertManager) checkCondition(value float64, condition AlertCondition, threshold float64) bool {
	switch condition {
	case AlertConditionGreaterThan:
		return value > threshold
	case AlertConditionLessThan:
		return value < threshold
	case AlertConditionEqual:
		return value == threshold
	case AlertConditionNotEqual:
		return value != threshold
	case AlertConditionGreaterOrEqual:
		return value >= threshold
	case AlertConditionLessOrEqual:
		return value <= threshold
	default:
		return false
	}
}

// generateAlertMessage 生成告警消息
func (am *AlertManager) generateAlertMessage(rule *AlertRule, value float64) string {
	return fmt.Sprintf("Alert: %s - %s %s %.2f (threshold: %.2f)",
		rule.Name, rule.MetricName, rule.Condition, value, rule.Threshold)
}

// sendAlert 发送告警
func (am *AlertManager) sendAlert(ctx context.Context, alert *Alert) {
	for _, notifier := range am.notifiers {
		if err := notifier.SendAlert(ctx, alert); err != nil {
			logger.Error("Failed to send alert via %s: %v", notifier.GetType(), err)
		} else {
			logger.Debug("Alert sent via %s: %s", notifier.GetType(), alert.ID)
		}
	}

	// 更新发送统计
	am.mutex.Lock()
	alert.SendCount++
	now := time.Now()
	alert.LastSent = &now
	am.mutex.Unlock()
}

// GetAlert 获取告警
func (am *AlertManager) GetAlert(alertID string) (*Alert, bool) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return nil, false
	}

	// 返回副本
	alertCopy := *alert
	return &alertCopy, true
}

// GetAllAlerts 获取所有告警
func (am *AlertManager) GetAllAlerts() map[string]*Alert {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	result := make(map[string]*Alert)
	for id, alert := range am.alerts {
		alertCopy := *alert
		result[id] = &alertCopy
	}

	return result
}

// GetActiveAlerts 获取活跃告警
func (am *AlertManager) GetActiveAlerts() map[string]*Alert {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	result := make(map[string]*Alert)
	for id, alert := range am.alerts {
		if alert.Status == AlertStatusFiring {
			alertCopy := *alert
			result[id] = &alertCopy
		}
	}

	return result
}

// SilenceAlert 静默告警
func (am *AlertManager) SilenceAlert(alertID string, duration time.Duration) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert not found: %s", alertID)
	}

	alert.Status = AlertStatusSilenced
	alert.Metadata["silenced_until"] = time.Now().Add(duration)

	logger.Info("Alert silenced: %s for %v", alertID, duration)
	return nil
}

// cleanupOldAlerts 清理过期告警
func (am *AlertManager) cleanupOldAlerts() {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	cutoff := time.Now().Add(-am.config.RetentionPeriod)
	cleaned := 0

	for id, alert := range am.alerts {
		// 删除过期的已解决告警
		if alert.Status == AlertStatusResolved && alert.EndTime != nil && alert.EndTime.Before(cutoff) {
			delete(am.alerts, id)
			cleaned++
		}
	}

	// 如果告警数量超过限制，删除最旧的已解决告警
	if len(am.alerts) > am.config.MaxAlerts {
		// 这里可以实现更复杂的清理逻辑
		logger.Warn("Alert count exceeds maximum: %d", len(am.alerts))
	}

	if cleaned > 0 {
		logger.Debug("Cleaned up %d old alerts", cleaned)
	}
}

// GetAlertStats 获取告警统计
func (am *AlertManager) GetAlertStats() *AlertStats {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	stats := &AlertStats{
		TotalRules:   len(am.rules),
		EnabledRules: 0,
		TotalAlerts:  len(am.alerts),
		ActiveAlerts: 0,
		AlertsBySeverity: make(map[AlertSeverity]int),
	}

	for _, rule := range am.rules {
		if rule.Enabled {
			stats.EnabledRules++
		}
	}

	for _, alert := range am.alerts {
		if alert.Status == AlertStatusFiring {
			stats.ActiveAlerts++
		}
		stats.AlertsBySeverity[alert.Severity]++
	}

	return stats
}

// AlertStats 告警统计
type AlertStats struct {
	TotalRules       int                        `json:"total_rules"`
	EnabledRules     int                        `json:"enabled_rules"`
	TotalAlerts      int                        `json:"total_alerts"`
	ActiveAlerts     int                        `json:"active_alerts"`
	AlertsBySeverity map[AlertSeverity]int      `json:"alerts_by_severity"`
}
