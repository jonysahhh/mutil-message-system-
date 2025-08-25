package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/queue"
	"multi-message-system/pkg/snowflake"

	"github.com/redis/go-redis/v9"
)

// EmailHandler 邮件处理器
type EmailHandler struct {
	name string
}

func (h *EmailHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
	msg := message.Message

	fmt.Printf("📧 [%s] Processing EMAIL message:\n", h.name)
	fmt.Printf("   ID: %d\n", msg.ID)
	fmt.Printf("   Title: %s\n", msg.Title)
	fmt.Printf("   Recipient: %s\n", msg.Recipient)
	fmt.Printf("   Content: %s\n", msg.Content)
	fmt.Printf("   Priority: %s\n", msg.Priority)

	// 模拟邮件发送处理时间
	time.Sleep(200 * time.Millisecond)

	// 模拟偶尔失败的情况
	if msg.Content == "fail" {
		return fmt.Errorf("simulated email sending failure")
	}

	fmt.Printf("✅ Email sent successfully to %s\n\n", msg.Recipient)
	return nil
}

// SMSHandler 短信处理器
type SMSHandler struct {
	name string
}

func (h *SMSHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
	msg := message.Message

	fmt.Printf("📱 [%s] Processing SMS message:\n", h.name)
	fmt.Printf("   ID: %d\n", msg.ID)
	fmt.Printf("   Title: %s\n", msg.Title)
	fmt.Printf("   Recipient: %s\n", msg.Recipient)
	fmt.Printf("   Content: %s\n", msg.Content)
	fmt.Printf("   Priority: %s\n", msg.Priority)

	// 模拟短信发送处理时间
	time.Sleep(100 * time.Millisecond)

	fmt.Printf("✅ SMS sent successfully to %s\n\n", msg.Recipient)
	return nil
}

// PushHandler 推送处理器
type PushHandler struct {
	name string
}

func (h *PushHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
	msg := message.Message

	fmt.Printf("🔔 [%s] Processing PUSH message:\n", h.name)
	fmt.Printf("   ID: %d\n", msg.ID)
	fmt.Printf("   Title: %s\n", msg.Title)
	fmt.Printf("   Recipient: %s\n", msg.Recipient)
	fmt.Printf("   Content: %s\n", msg.Content)
	fmt.Printf("   Priority: %s\n", msg.Priority)

	// 模拟推送处理时间
	time.Sleep(50 * time.Millisecond)

	fmt.Printf("✅ Push notification sent successfully to %s\n\n", msg.Recipient)
	return nil
}

// WebhookHandler Webhook处理器
type WebhookHandler struct {
	name string
}

func (h *WebhookHandler) HandleMessage(ctx context.Context, message *queue.QueueMessage) error {
	msg := message.Message

	fmt.Printf("🌐 [%s] Processing WEBHOOK message:\n", h.name)
	fmt.Printf("   ID: %d\n", msg.ID)
	fmt.Printf("   Title: %s\n", msg.Title)
	fmt.Printf("   Recipient: %s\n", msg.Recipient)
	fmt.Printf("   Content: %s\n", msg.Content)
	fmt.Printf("   Priority: %s\n", msg.Priority)

	// 模拟Webhook调用处理时间
	time.Sleep(300 * time.Millisecond)

	fmt.Printf("✅ Webhook called successfully to %s\n\n", msg.Recipient)
	return nil
}

func main3() {
	// 初始化logger
	logger.Init("info", "text")

	// 创建Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	// 测试Redis连接
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	// 清理测试数据
	redisClient.FlushDB(ctx)

	// 创建队列管理器
	manager := queue.NewManager(redisClient)

	fmt.Println("🚀 Setting up message handlers...")

	// 方法1: 单个注册处理器
	manager.RegisterHandler("urgent_priority", &EmailHandler{name: "UrgentEmailHandler"})
	manager.RegisterHandler("high_priority", &SMSHandler{name: "HighSMSHandler"})
	manager.RegisterHandler("medium_priority", &PushHandler{name: "MediumPushHandler"})
	manager.RegisterHandler("low_priority", &WebhookHandler{name: "LowWebhookHandler"})

	// 方法2: 批量注册处理器
	additionalHandlers := map[string]queue.MessageHandler{
		"message_processing": &EmailHandler{name: "DefaultEmailHandler"},
		"retry_queue":        &EmailHandler{name: "RetryEmailHandler"},
	}
	manager.RegisterHandlers(additionalHandlers)

	fmt.Println("✅ All handlers registered successfully")

	// 启动管理器
	if err := manager.Start(ctx); err != nil {
		log.Fatal("Failed to start queue manager:", err)
	}

	fmt.Println("🚀 Queue manager started with custom handlers")

	// 创建测试消息
	messages := []*model.Message{
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Critical System Alert",
			Content:     "Database connection lost!",
			Priority:    model.PriorityUrgent,
			Recipient:   "admin@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "monitoring",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Important Notification",
			Content:     "Your order has been shipped",
			Priority:    model.PriorityHigh,
			Recipient:   "+1234567890",
			ChannelType: model.ChannelTypeSMS,
			Source:      "order",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "App Update Available",
			Content:     "New version 2.0 is available",
			Priority:    model.PriorityMedium,
			Recipient:   "user123",
			ChannelType: model.ChannelTypePush,
			Source:      "app",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Weekly Report",
			Content:     "Your weekly summary is ready",
			Priority:    model.PriorityLow,
			Recipient:   "https://webhook.example.com/report",
			ChannelType: model.ChannelTypeWebhook,
			Source:      "reporting",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Test Failure",
			Content:     "fail", // 这个消息会失败
			Priority:    model.PriorityHigh,
			Recipient:   "test@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "test",
		},
	}

	// 发送消息到队列
	fmt.Println("\n📤 Sending messages to queues with custom handlers...")
	for i, msg := range messages {
		if err := manager.EnqueueMessageWithPriority(ctx, msg); err != nil {
			log.Printf("Failed to enqueue message %d: %v", i+1, err)
		} else {
			fmt.Printf("📨 Enqueued %s priority message: %s\n", msg.Priority, msg.Title)
		}
	}

	// 等待消息处理
	fmt.Println("\n⏳ Processing messages for 15 seconds...")
	time.Sleep(15 * time.Second)

	// 获取处理统计
	fmt.Println("\n📊 Processing Statistics:")
	stats, err := manager.GetSchedulerStats(ctx)
	if err != nil {
		log.Printf("Failed to get scheduler stats: %v", err)
	} else {
		fmt.Printf("Total Workers: %d/%d\n", stats.TotalWorkers, stats.MaxWorkers)

		for queueName, queueStats := range stats.QueueStats {
			fmt.Printf("Queue %s: Workers=%d, Length=%d, Processing=%d\n",
				queueName, queueStats.CurrentWorkers, queueStats.QueueLength, queueStats.ProcessingCount)
		}
	}

	// 停止管理器
	fmt.Println("\n🛑 Stopping queue manager...")
	if err := manager.Stop(ctx); err != nil {
		log.Printf("Failed to stop manager: %v", err)
	} else {
		fmt.Println("✅ Queue manager stopped successfully")
	}

	fmt.Println("\n🎉 Worker binding demonstration completed!")
}
