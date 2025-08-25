package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/database"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/internal/service"

	"github.com/redis/go-redis/v9"
)

func main5() {
	// 初始化配置
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "postgres",
			Password: "password",
			DBName:   "message_system",
		},
		Redis: config.RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "",
			DB:       0,
		},
	}

	// 初始化数据库
	db, err := database.Init(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 初始化Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 测试Redis连接
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// 创建仓库
	messageRepo := repository.NewMessageRepository(db)
	channelRepo := repository.NewChannelRepository(db)

	// 创建消息发送服务
	messageSender, err := service.NewMessageSenderService(
		db,
		redisClient,
		messageRepo,
		channelRepo,
	)
	if err != nil {
		log.Fatalf("Failed to create message sender service: %v", err)
	}

	// 创建示例渠道配置
	if err := createSampleChannels(ctx, channelRepo); err != nil {
		log.Fatalf("Failed to create sample channels: %v", err)
	}

	// 启动消息发送服务
	if err := messageSender.Start(ctx); err != nil {
		log.Fatalf("Failed to start message sender service: %v", err)
	}
	defer func() {
		if err := messageSender.Stop(ctx); err != nil {
			log.Printf("Failed to stop message sender service: %v", err)
		}
	}()

	fmt.Println("Message sender service started successfully!")

	// 示例1: 发送邮件消息（异步）
	emailMessage := &model.Message{
		Title:       "Welcome to Our Service",
		Content:     "Thank you for joining our service. We're excited to have you!",
		ContentType: model.ContentTypeHTML,
		Recipient:   "user@example.com",
		ChannelType: model.ChannelTypeEmail,
		Source:      "example_app",
		Priority:    model.PriorityMedium,
		RequestID:   "req_001",
	}

	fmt.Println("Sending email message asynchronously...")
	if err := messageSender.SendMessage(ctx, emailMessage); err != nil {
		log.Printf("Failed to send email message: %v", err)
	} else {
		fmt.Printf("Email message queued successfully with ID: %d\n", emailMessage.ID)
	}

	// 示例2: 发送短信消息（同步）
	smsMessage := &model.Message{
		Title:       "Verification Code",
		Content:     "Your verification code is: 123456",
		ContentType: model.ContentTypeText,
		Recipient:   "+1234567890",
		ChannelType: model.ChannelTypeSMS,
		Source:      "example_app",
		Priority:    model.PriorityHigh,
		RequestID:   "req_002",
	}

	fmt.Println("Sending SMS message synchronously...")
	err = messageSender.SendMessageSync(ctx, smsMessage)
	if err != nil {
		log.Printf("Failed to send SMS message: %v", err)
	} else {
		fmt.Printf("SMS message sent successfully: %+v\n", smsMessage)
	}

	// 示例3: 发送Webhook消息（异步）
	webhookMessage := &model.Message{
		Title:       "Order Notification",
		Content:     `{"order_id": "12345", "status": "completed", "amount": 99.99}`,
		ContentType: model.ContentTypeJSON,
		Recipient:   "https://api.example.com/webhook",
		ChannelType: model.ChannelTypeWebhook,
		Source:      "example_app",
		Priority:    model.PriorityMedium,
		RequestID:   "req_003",
		Metadata: map[string]interface{}{
			"order_id":    "12345",
			"customer_id": "cust_001",
		},
	}

	fmt.Println("Sending webhook message asynchronously...")
	if err := messageSender.SendMessage(ctx, webhookMessage); err != nil {
		log.Printf("Failed to send webhook message: %v", err)
	} else {
		fmt.Printf("Webhook message queued successfully with ID: %d\n", webhookMessage.ID)
	}

	// 示例4: 发送定时消息
	scheduledMessage := &model.Message{
		Title:       "Reminder",
		Content:     "Don't forget about your appointment tomorrow!",
		ContentType: model.ContentTypeText,
		Recipient:   "user@example.com",
		ChannelType: model.ChannelTypeEmail,
		Source:      "example_app",
		Priority:    model.PriorityLow,
		RequestID:   "req_004",
		ScheduledAt: &[]time.Time{time.Now().Add(time.Minute * 5)}[0], // 5分钟后发送
	}

	fmt.Println("Scheduling message for 5 minutes later...")
	if err := messageSender.SendMessage(ctx, scheduledMessage); err != nil {
		log.Printf("Failed to schedule message: %v", err)
	} else {
		fmt.Printf("Message scheduled successfully with ID: %d\n", scheduledMessage.ID)
	}

	// 等待一段时间让消息处理
	fmt.Println("Waiting for messages to be processed...")
	time.Sleep(time.Second * 10)

	// 获取服务统计信息
	stats, err := messageSender.GetServiceStats(ctx)
	if err != nil {
		log.Printf("Failed to get service stats: %v", err)
	} else {
		fmt.Printf("Service Statistics: %+v\n", stats)
	}

	fmt.Println("Example completed!")
}

// createSampleChannels 创建示例渠道配置
func createSampleChannels(ctx context.Context, channelRepo *repository.ChannelRepository) error {
	// 邮件渠道
	emailChannel := &model.Channel{
		Type:        model.ChannelTypeEmail,
		Name:        "Gmail SMTP",
		Description: "Gmail SMTP email channel",
		AuthConfig: map[string]interface{}{
			"host":     "smtp.gmail.com",
			"port":     587,
			"username": "your-email@gmail.com",
			"password": "your-app-password",
			"from":     "your-email@gmail.com",
			"use_tls":  true,
		},
		Settings: map[string]interface{}{
			"timeout": 30,
		},
		MaxConcurrency: 5,
		Timeout:        30,
		MaxRetries:     3,
		Enabled:        true,
		Status:         model.ChannelStatusUnknown,
	}

	// 短信渠道
	smsChannel := &model.Channel{
		Type:        model.ChannelTypeSMS,
		Name:        "Aliyun SMS",
		Description: "Aliyun SMS service",
		AuthConfig: map[string]interface{}{
			"provider":   "aliyun",
			"access_key": "your-access-key",
			"secret_key": "your-secret-key",
			"region":     "cn-hangzhou",
			"sign_name":  "Your Company",
		},
		Settings: map[string]interface{}{
			"timeout": 30,
		},
		MaxConcurrency: 10,
		Timeout:        30,
		MaxRetries:     3,
		Enabled:        true,
		Status:         model.ChannelStatusUnknown,
	}

	// Webhook渠道
	webhookChannel := &model.Channel{
		Type:        model.ChannelTypeWebhook,
		Name:        "API Webhook",
		Description: "HTTP webhook for API notifications",
		AuthConfig: map[string]interface{}{
			"url": "https://api.example.com/webhook",
			"headers": map[string]string{
				"Authorization": "Bearer your-token",
			},
		},
		Settings: map[string]interface{}{
			"method":       "POST",
			"content_type": "application/json",
			"timeout":      30,
			"max_retries":  3,
		},
		MaxConcurrency: 5,
		Timeout:        30,
		MaxRetries:     3,
		Enabled:        true,
		Status:         model.ChannelStatusUnknown,
	}

	// 创建渠道
	channels := []*model.Channel{emailChannel, smsChannel, webhookChannel}
	for _, channel := range channels {
		if err := channelRepo.Create(ctx, channel); err != nil {
			return fmt.Errorf("failed to create channel %s: %w", channel.Name, err)
		}
		fmt.Printf("Created channel: %s (ID: %d)\n", channel.Name, channel.ID)
	}

	return nil
}
