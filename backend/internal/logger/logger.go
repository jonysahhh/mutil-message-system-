package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

var log *logrus.Logger

// Init 初始化日志
func Init(level, format string) {
	log = logrus.New()

	// 设置日志级别
	switch level {
	case "debug":
		log.SetLevel(logrus.DebugLevel)
	case "info":
		log.SetLevel(logrus.InfoLevel)
	case "warn":
		log.SetLevel(logrus.WarnLevel)
	case "error":
		log.SetLevel(logrus.ErrorLevel)
	default:
		log.SetLevel(logrus.InfoLevel)
	}

	// 设置日志格式
	if format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// 设置输出
	log.SetOutput(os.Stdout)
}

// GetLogger 获取日志实例
func GetLogger() *logrus.Logger {
	return log
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	log.Debugf(format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	log.Infof(format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	log.Warnf(format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	log.Errorf(format, args...)
}

// Fatal 致命错误日志
func Fatal(format string, args ...interface{}) {
	log.Fatalf(format, args...)
}

// WithField 添加字段
func WithField(key string, value interface{}) *logrus.Entry {
	return log.WithField(key, value)
}

// WithFields 添加多个字段
func WithFields(fields logrus.Fields) *logrus.Entry {
	return log.WithFields(fields)
}

// Initialize 初始化日志（兼容性函数）
func Initialize(level, format, output string) error {
	Init(level, format)
	return nil
}

// IsDebugEnabled 检查是否启用调试模式
func IsDebugEnabled() bool {
	return log.IsLevelEnabled(logrus.DebugLevel)
}

// InfoWithFields 带字段的信息日志
func InfoWithFields(message string, fields map[string]interface{}) {
	log.WithFields(logrus.Fields(fields)).Info(message)
}

// WarnWithFields 带字段的警告日志
func WarnWithFields(message string, fields map[string]interface{}) {
	log.WithFields(logrus.Fields(fields)).Warn(message)
}

// ErrorWithFields 带字段的错误日志
func ErrorWithFields(message string, fields map[string]interface{}) {
	log.WithFields(logrus.Fields(fields)).Error(message)
}

// DebugWithFields 带字段的调试日志
func DebugWithFields(message string, fields map[string]interface{}) {
	log.WithFields(logrus.Fields(fields)).Debug(message)
}
