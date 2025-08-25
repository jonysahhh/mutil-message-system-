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

func main1() {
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

	fmt.Println("🚀 Setting up function-based message handlers...")

	// 方法1: 单个函数注册
	manager.RegisterHandlerFunc("urgent_priority", func(ctx context.Context, message *queue.QueueMessage) error {
		msg := message.Message
		fmt.Printf("🚨 [URGENT] Processing message: %s\n", msg.Title)
		fmt.Printf("   Content: %s\n", msg.Content)
		fmt.Printf("   Recipient: %s\n", msg.Recipient)

		// 紧急消息快速处理
		time.Sleep(50 * time.Millisecond)

		fmt.Printf("✅ Urgent message processed successfully\n\n")
		return nil
	})

	manager.RegisterHandlerFunc("high_priority", func(ctx context.Context, message *queue.QueueMessage) error {
		msg := message.Message
		fmt.Printf("⚡ [HIGH] Processing message: %s\n", msg.Title)
		fmt.Printf("   Content: %s\n", msg.Content)
		fmt.Printf("   Recipient: %s\n", msg.Recipient)

		// 高优先级消息处理
		time.Sleep(100 * time.Millisecond)

		// 模拟偶尔失败
		if msg.Content == "fail" {
			return fmt.Errorf("simulated processing failure")
		}

		fmt.Printf("✅ High priority message processed successfully\n\n")
		return nil
	})

	// 方法2: 批量函数注册
	handlerFuncs := map[string]queue.MessageHandlerFunc{
		"medium_priority": func(ctx context.Context, message *queue.QueueMessage) error {
			msg := message.Message
			fmt.Printf("📋 [MEDIUM] Processing message: %s\n", msg.Title)
			fmt.Printf("   Content: %s\n", msg.Content)
			fmt.Printf("   Recipient: %s\n", msg.Recipient)

			// 中等优先级消息处理
			time.Sleep(150 * time.Millisecond)

			fmt.Printf("✅ Medium priority message processed successfully\n\n")
			return nil
		},

		"low_priority": func(ctx context.Context, message *queue.QueueMessage) error {
			msg := message.Message
			fmt.Printf("📝 [LOW] Processing message: %s\n", msg.Title)
			fmt.Printf("   Content: %s\n", msg.Content)
			fmt.Printf("   Recipient: %s\n", msg.Recipient)

			// 低优先级消息处理
			time.Sleep(200 * time.Millisecond)

			fmt.Printf("✅ Low priority message processed successfully\n\n")
			return nil
		},

		"message_processing": func(ctx context.Context, message *queue.QueueMessage) error {
			msg := message.Message
			fmt.Printf("📨 [DEFAULT] Processing message: %s\n", msg.Title)
			fmt.Printf("   Content: %s\n", msg.Content)
			fmt.Printf("   Recipient: %s\n", msg.Recipient)

			// 默认消息处理
			time.Sleep(120 * time.Millisecond)

			fmt.Printf("✅ Default message processed successfully\n\n")
			return nil
		},
	}

	// 批量注册处理器函数
	manager.RegisterHandlerFuncs(handlerFuncs)

	fmt.Println("✅ All function handlers registered successfully")

	// 启动管理器
	if err := manager.Start(ctx); err != nil {
		log.Fatal("Failed to start queue manager:", err)
	}

	fmt.Println("🚀 Queue manager started with function handlers")

	// 创建测试消息
	messages := []*model.Message{
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "System Critical Alert",
			Content:     "Database server is down!",
			Priority:    model.PriorityUrgent,
			Recipient:   "admin@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "monitoring",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Payment Processed",
			Content:     "Your payment has been processed successfully",
			Priority:    model.PriorityHigh,
			Recipient:   "customer@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "payment",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Weekly Newsletter",
			Content:     "Check out this week's updates",
			Priority:    model.PriorityMedium,
			Recipient:   "subscribers@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "newsletter",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "System Maintenance",
			Content:     "Scheduled maintenance completed",
			Priority:    model.PriorityLow,
			Recipient:   "users@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "maintenance",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Test Failure Message",
			Content:     "fail", // 这个消息会失败
			Priority:    model.PriorityHigh,
			Recipient:   "test@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "test",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Default Priority Message",
			Content:     "This message has no specific priority",
			Priority:    "", // 默认优先级
			Recipient:   "default@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "default",
		},
	}

	// 发送消息到队列
	fmt.Println("\n📤 Sending messages to queues with function handlers...")
	for i, msg := range messages {
		var err error
		if msg.Priority == "" {
			// 默认队列
			err = manager.EnqueueMessage(ctx, "message_processing", msg)
		} else {
			// 优先级队列
			err = manager.EnqueueMessageWithPriority(ctx, msg)
		}

		if err != nil {
			log.Printf("Failed to enqueue message %d: %v", i+1, err)
		} else {
			priority := msg.Priority
			if priority == "" {
				priority = "default"
			}
			fmt.Printf("📨 Enqueued %s priority message: %s\n", priority, msg.Title)
		}
	}

	// 等待消息处理
	fmt.Println("\n⏳ Processing messages for 12 seconds...")
	time.Sleep(12 * time.Second)

	// 获取处理统计
	fmt.Println("\n📊 Processing Statistics:")
	stats, err := manager.GetSchedulerStats(ctx)
	if err != nil {
		log.Printf("Failed to get scheduler stats: %v", err)
	} else {
		fmt.Printf("Total Workers: %d/%d\n", stats.TotalWorkers, stats.MaxWorkers)
		fmt.Printf("Scheduler Running: %v\n", stats.IsRunning)

		fmt.Println("\nQueue Details:")
		for queueName, queueStats := range stats.QueueStats {
			if queueStats.QueueLength > 0 || queueStats.ProcessingCount > 0 || queueStats.CurrentWorkers > 0 {
				fmt.Printf("  %s:\n", queueName)
				fmt.Printf("    Workers: %d/%d\n", queueStats.CurrentWorkers, queueStats.MaxWorkers)
				fmt.Printf("    Queue Length: %d\n", queueStats.QueueLength)
				fmt.Printf("    Processing: %d\n", queueStats.ProcessingCount)
				fmt.Printf("    Weight: %d\n", queueStats.Weight)
			}
		}
	}

	// 获取传统队列统计
	queueStats, err := manager.GetQueueStats(ctx)
	if err != nil {
		log.Printf("Failed to get queue stats: %v", err)
	} else {
		fmt.Println("\nTraditional Queue Stats:")
		for name, stats := range queueStats {
			if stats.Length > 0 || stats.Processing > 0 {
				fmt.Printf("  %s: Length=%d, Processing=%d\n", name, stats.Length, stats.Processing)
			}
		}
	}

	// 停止管理器
	fmt.Println("\n🛑 Stopping queue manager...")
	if err := manager.Stop(ctx); err != nil {
		log.Printf("Failed to stop manager: %v", err)
	} else {
		fmt.Println("✅ Queue manager stopped successfully")
	}

	fmt.Println("\n🎉 Function-based worker binding demonstration completed!")
}
