package queue

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
	"testing"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/snowflake"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func setupTestRedis() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0, // 使用测试数据库
	})
}

func setupTest() {
	// 初始化logger
	logger.Init("debug", "text")
}

// 测试基本队列操作
func TestQueueBasicOperations(t *testing.T) {
	ctx := context.Background()

	setupTest()
	redisClient := setupTestRedis()
	r, err := redisClient.Ping(ctx).Result()
	fmt.Println(r)
	assert.NoError(t, err)

	// defer redisClient.FlushDB(ctx)

	// 测试基本队列操作
	config := &config.QueueConfig{
		MaxLength:               24,
		MaxRetries:              3,
		DefaultWorkers:          3,
		MaxMessageSize:          1024,
		EnablePriorityScheduler: false,
		SchedulerConfig: &config.PrioritySchedulerConfig{
			ScheduleInterval:     100 * time.Millisecond,
			WorkerAdjustInterval: 1 * time.Second,
			MaxTotalWorkers:      10,
			MinWorkersPerQueue:   1,
		},
		VisibilityTimeout: 30 * time.Second,
		RetryDelay:        5 * time.Second,
	}

	queue := NewQueue("test", redisClient, config)

	// 测试入队
	message := &model.Message{
		ID:          snowflake.GenerateIDString(),
		Content:     "Test message",
		Priority:    model.PriorityMedium,
		Recipient:   "test@example.com",
		ChannelType: model.ChannelTypeEmail,
	}

	err = queue.Enqueue(ctx, message)
	assert.NoError(t, err)

	// 测试出队
	// queueMsg, err := queue.Dequeue(ctx)
	// assert.NoError(t, err)
	// fmt.Println(queueMsg)

	// // // 测试ACK
	// err = queue.Ack(ctx, queueMsg.ID)
	// assert.NoError(t, err)
}

// SendEmail 发送邮件函数
func SendEmail(config *EmailConfig) error {
	// 认证信息
	auth := smtp.PlainAuth("", config.From, config.Password, config.Host)

	// TLS配置
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         config.Host,
	}

	// 连接服务器
	conn, err := tls.Dial("tcp", config.Host+":"+config.Port, tlsConfig)
	if err != nil {
		return fmt.Errorf("连接服务器失败: %v", err)
	}
	defer conn.Close()

	// 创建SMTP客户端
	client, err := smtp.NewClient(conn, config.Host)
	if err != nil {
		return fmt.Errorf("创建SMTP客户端失败: %v", err)
	}
	defer client.Close()

	// 认证
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("认证失败: %v", err)
	}

	// 设置发件人
	if err = client.Mail(config.From); err != nil {
		return fmt.Errorf("设置发件人失败: %v", err)
	}

	// 设置收件人
	for _, to := range config.To {
		if err = client.Rcpt(to); err != nil {
			return fmt.Errorf("设置收件人失败: %v", err)
		}
	}

	// 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("准备写入邮件内容失败: %v", err)
	}

	// 构建邮件内容
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		config.From, strings.Join(config.To, ";"), config.Subject, config.Body)

	// 写入邮件内容
	_, err = w.Write([]byte(msg))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %v", err)
	}

	// 关闭写入
	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭写入失败: %v", err)
	}

	// 退出
	err = client.Quit()
	if err != nil {
		return fmt.Errorf("退出失败: %v", err)
	}

	return nil
}

type EmailConfig struct {
	From     string   // 发件人邮箱
	Password string   // 授权码，不是QQ密码
	Host     string   // 邮件服务器主机
	Port     string   // 邮件服务器端口
	To       []string // 收件人邮箱列表
	Subject  string   // 邮件主题
	Body     string   // 邮件内容
}

func TestEmail(t *testing.T) {
	// 配置邮件参数
	config := &EmailConfig{
		From:     "2297646354@qq.com", // 替换为你的QQ邮箱
		Password: "hlmvftgsojjsechb",  // 替换为你的授权码
		Host:     "smtp.qq.com",
		Port:     "465",
		To:       []string{"2297646354@qq.com"}, // 替换为收件人邮箱
		Subject:  "Go语言发送QQ邮件测试",
		Body:     "这是一封使用Go语言通过QQ邮箱SMTP服务发送的测试邮件。\n\nHello from Go!",
	}

	// 发送邮件
	err := SendEmail(config)
	if err != nil {
		fmt.Printf("发送邮件失败: %v\n", err)
		return
	}

	fmt.Println("邮件发送成功!")

}

// 测试优先级调度器
func TestManagerWithPriorityScheduler(t *testing.T) {
	setupTest()
	redisClient := setupTestRedis()
	// defer redisClient.FlushDB(context.Background())

	// 创建管理器
	manager := NewManager(redisClient)

	ctx := context.Background()

	// 启动管理器
	err := manager.Start(ctx)
	assert.NoError(t, err)

	// 测试消息入队
	urgentMsg := &model.Message{
		ID:          snowflake.GenerateIDString(),
		Content:     "Urgent message",
		Priority:    model.PriorityMedium,
		Recipient:   "urgent@example.com",
		ChannelType: model.ChannelTypeEmail,
	}

	err = manager.EnqueueMessageWithPriority(ctx, urgentMsg)
	assert.NoError(t, err)

	// 等待一段时间让调度器工作
	time.Sleep(2 * time.Second)

	// 获取统计信息
	if manager.priorityScheduler != nil {
		stats, err := manager.GetSchedulerStats(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, stats)
		assert.True(t, stats.TotalWorkers > 0)
	}

	// 停止管理器
	err = manager.Stop(ctx)
	assert.NoError(t, err)
}

// 测试队列权重调整
func TestQueueWeightAdjustment(t *testing.T) {
	setupTest()
	redisClient := setupTestRedis()
	defer redisClient.FlushDB(context.Background())

	manager := NewManager(redisClient)
	ctx := context.Background()

	err := manager.Start(ctx)
	assert.NoError(t, err)

	// 测试权重调整
	err = manager.AdjustQueueWeight("urgent_priority", 50)
	if manager.priorityScheduler != nil {
		assert.NoError(t, err)
	} else {
		assert.Error(t, err) // 如果调度器未启用，应该返回错误
	}

	err = manager.Stop(ctx)
	assert.NoError(t, err)
}

// 测试传统工作者
func TestTraditionalWorkers(t *testing.T) {
	setupTest()
	redisClient := setupTestRedis()
	defer redisClient.FlushDB(context.Background())

	// 禁用优先级调度器，测试传统工作者
	manager := NewManager(redisClient)
	ctx := context.Background()

	err := manager.Start(ctx)
	assert.NoError(t, err)

	// 测试消息入队
	message := &model.Message{
		ID:          snowflake.GenerateIDString(),
		Content:     "Test message",
		Priority:    model.PriorityMedium,
		Recipient:   "test@example.com",
		ChannelType: model.ChannelTypeEmail,
	}

	err = manager.EnqueueMessage(ctx, "message_processing", message)
	assert.NoError(t, err)

	// 等待处理
	time.Sleep(1 * time.Second)

	// 获取队列统计
	stats, err := manager.GetQueueStats(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, stats)

	err = manager.Stop(ctx)
	assert.NoError(t, err)
}
