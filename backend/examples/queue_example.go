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

func main2() {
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
	// 创建队列管理器
	manager := queue.NewManager(redisClient)

	// 启动管理器
	if err := manager.Start(ctx); err != nil {
		log.Fatal("Failed to start queue manager:", err)
	}

	fmt.Println("🚀 Queue manager started with priority scheduler")

	// 创建不同优先级的测试消息
	messages := []*model.Message{
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "System Alert",
			Content:     "Critical system error detected!",
			Priority:    model.PriorityUrgent,
			Recipient:   "admin@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "monitoring",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Important Update",
			Content:     "New feature deployment completed",
			Priority:    model.PriorityHigh,
			Recipient:   "team@example.com",
			ChannelType: model.ChannelTypeEmail,
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Weekly Report",
			Content:     "Weekly performance report is ready",
			Priority:    model.PriorityMedium,
			Recipient:   "manager@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "reporting",
		},
		{
			ID:          snowflake.GenerateIDString(),
			Title:       "Newsletter",
			Content:     "Monthly newsletter content",
			Priority:    model.PriorityLow,
			Recipient:   "subscribers@example.com",
			ChannelType: model.ChannelTypeEmail,
			Source:      "marketing",
		},
	}

	// 发送消息到队列
	fmt.Println("\n📤 Sending messages to priority queues...")
	for i, msg := range messages {
		if err := manager.EnqueueMessageWithPriority(ctx, msg); err != nil {
			log.Printf("Failed to enqueue message %d: %v", i+1, err)
		} else {
			fmt.Printf("✅ Enqueued %s priority message: %s\n", msg.Priority, msg.Title)
		}
	}

	// 等待消息处理
	fmt.Println("\n⏳ Processing messages for 10 seconds...")
	time.Sleep(10 * time.Second)

	// 获取队列统计信息
	fmt.Println("\n📊 Queue Statistics:")
	stats, err := manager.GetSchedulerStats(ctx)
	if err != nil {
		log.Printf("Failed to get scheduler stats: %v", err)
	} else {
		fmt.Printf("Total Workers: %d/%d\n", stats.TotalWorkers, stats.MaxWorkers)
		fmt.Printf("Scheduler Running: %v\n", stats.IsRunning)

		fmt.Println("\nQueue Details:")
		for queueName, queueStats := range stats.QueueStats {
			fmt.Printf("  %s:\n", queueName)
			fmt.Printf("    Weight: %d (Current: %d)\n", queueStats.Weight, queueStats.CurrentWeight)
		}
	}

	// 停止管理器
	fmt.Println("\n🛑 Stopping queue manager...")
	if err := manager.Stop(ctx); err != nil {
		log.Printf("Failed to stop manager: %v", err)
	} else {
		fmt.Println("✅ Queue manager stopped successfully")
	}

	fmt.Println("\n🎉 Priority queue demonstration completed!")
}
