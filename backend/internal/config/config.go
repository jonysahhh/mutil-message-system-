package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Log           LogConfig           `mapstructure:"log"`
	Queue         QueueConfig         `mapstructure:"queue"`
	MessageSender MessageSenderConfig `mapstructure:"message_sender"`
}

var configInstance Config

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         string `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	CORS         struct {
		AllowOrigins []string `mapstructure:"allow_origins"`
		AllowMethods []string `mapstructure:"allow_methods"`
		AllowHeaders []string `mapstructure:"allow_headers"`
	} `mapstructure:"cors"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	SSLMode      string `mapstructure:"sslmode"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxLifetime  int    `mapstructure:"max_lifetime"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret     string        `mapstructure:"secret"`
	ExpireTime time.Duration `mapstructure:"expire_time"`
	Issuer     string        `mapstructure:"issuer"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// QueueConfig 队列配置
type QueueConfig struct {
	DefaultWorkers          int                      `mapstructure:"default_workers"`
	MaxRetries              int                      `mapstructure:"max_retries"`
	RetryDelay              time.Duration            `mapstructure:"retry_delay"`
	VisibilityTimeout       time.Duration            `mapstructure:"visibility_timeout"`
	MaxLength               int                      `mapstructure:"max_length"`
	MaxMessageSize          int                      `mapstructure:"max_message_size"`
	EnablePriorityScheduler bool                     `mapstructure:"enable_priority_scheduler"`
	SchedulerConfig         *PrioritySchedulerConfig `mapstructure:"scheduler_config"`
}

// PrioritySchedulerConfig 优先级调度器配置
type PrioritySchedulerConfig struct {
	ScheduleInterval     time.Duration  `mapstructure:"schedule_interval"`
	WorkerAdjustInterval time.Duration  `mapstructure:"worker_adjust_interval"`
	MaxTotalWorkers      int            `mapstructure:"max_total_workers"`
	MinWorkersPerQueue   int            `mapstructure:"min_workers_per_queue"`
	QueueWeights         map[string]int `mapstructure:"queue_weights"`
}

// MessageSenderConfig 消息发送服务配置
type MessageSenderConfig struct {
	WorkerCount     int           `mapstructure:"worker_count"`
	QueueName       string        `mapstructure:"queue_name"`
	MaxRetries      int           `mapstructure:"max_retries"`
	RetryDelay      time.Duration `mapstructure:"retry_delay"`
	ProcessTimeout  time.Duration `mapstructure:"process_timeout"`
	EnableFallback  bool          `mapstructure:"enable_fallback"`
	FallbackChannel uint          `mapstructure:"fallback_channel"`
}

// Load 加载配置
func Load() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// 设置环境变量前缀
	viper.SetEnvPrefix("MMS")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件未找到，使用默认配置
			fmt.Println("Config file not found, using default configuration")
		} else {
			return fmt.Errorf("error reading config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return fmt.Errorf("error unmarshaling config: %w", err)
	}
	configInstance = config

	return nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.read_timeout", 60)
	viper.SetDefault("server.write_timeout", 60)
	viper.SetDefault("server.cors.allow_origins", []string{"*"})
	viper.SetDefault("server.cors.allow_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("server.cors.allow_headers", []string{"*"})

	// 数据库默认配置
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "password")
	viper.SetDefault("database.dbname", "multi_message_system")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 100)
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.max_lifetime", 3600)

	// Redis默认配置
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)

	// JWT默认配置
	viper.SetDefault("jwt.secret", "your-secret-key")
	viper.SetDefault("jwt.expire_time", 24*3600) // 24小时
	viper.SetDefault("jwt.issuer", "multi-message-system")

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")

	// 队列默认配置
	viper.SetDefault("queue.default_workers", 10)
	viper.SetDefault("queue.max_retries", 3)
	viper.SetDefault("queue.retry_delay", 30*time.Second)
	viper.SetDefault("queue.visibility_timeout", 5*time.Minute)
	viper.SetDefault("queue.max_message_size", 1024*1024) // 1MB
	viper.SetDefault("queue.enable_priority_scheduler", true)
	viper.SetDefault("queue.scheduler_config.schedule_interval", 100*time.Millisecond)
	viper.SetDefault("queue.scheduler_config.worker_adjust_interval", 5*time.Second)
	viper.SetDefault("queue.scheduler_config.max_total_workers", 50)
	viper.SetDefault("queue.scheduler_config.min_workers_per_queue", 1)
	viper.SetDefault("queue.scheduler_config.queue_weights", map[string]int{
		"urgent_priority": 20,
		"high_priority":   10,
		"medium_priority": 5,
		"low_priority":    2,
	})

	// 消息发送服务默认配置
	viper.SetDefault("message_sender.worker_count", 5)
	viper.SetDefault("message_sender.queue_name", "message_queue")
	viper.SetDefault("message_sender.max_retries", 3)
	viper.SetDefault("message_sender.retry_delay", 5*time.Second)
	viper.SetDefault("message_sender.process_timeout", 5*time.Minute)
	viper.SetDefault("message_sender.enable_fallback", false)
	viper.SetDefault("message_sender.fallback_channel", 0)
}

// 获取配置
func GetConfig() Config {
	return configInstance
}
