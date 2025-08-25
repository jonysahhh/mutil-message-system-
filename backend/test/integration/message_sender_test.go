package integration

import (
	"context"
	"testing"

	"multi-message-system/internal/config"
	"multi-message-system/internal/database"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/repository"
	"multi-message-system/internal/service"
	"multi-message-system/pkg/channels"
	"multi-message-system/pkg/snowflake"

	"github.com/stretchr/testify/assert"
)

func getSender() *service.MessageSenderService {
	config := config.GetConfig()

	// 初始化日志
	if err := logger.Initialize("info", "json", "stdout"); err != nil {
		panic(err)
	}

	// 初始化雪花ID生成器
	if err := snowflake.InitDefault(1); err != nil {
		panic(err)
	}

	// 创建数据库连接
	db, err := database.Init(config.Database)
	if err != nil {
		panic(err)
	}
	// 创建Redis连接
	rdb, err := database.InitRedis(config.Redis)
	if err != nil {
		panic(err)
	}

	messageRepo := repository.NewMessageRepository(db)
	channelRepo := repository.NewChannelRepository(db)

	messageSender, err := service.NewMessageSenderService(
		db,
		rdb,
		messageRepo,
		channelRepo,
	)
	return messageSender
}

func TestMessageSenderIntegration(t *testing.T) {
	messageSender := getSender()
	ctx := context.Background()
	messageSender.Start(ctx)
	var channelID uint = 1
	t.Run("SendMessageSync_Success", func(t *testing.T) {
		// 创建测试消息
		message := &model.Message{
			Title:       "Sync Test Message",
			Content:     "This is a synchronous test message",
			ContentType: model.ContentTypeText,
			Recipient:   "sync-test@example.com",
			ChannelType: model.ChannelTypeEmail,
			ChannelID:   &channelID,
			Source:      "integration_test",
			Priority:    model.PriorityHigh,
			RequestID:   "test_req_002",
		}

		// 同步异步发送消息
		err := messageSender.SendMessage(ctx, message)

		// 由于使用测试配置，发送可能失败，但应该有结果返回
		if err != nil {
			// 如果发送失败，检查是否是预期的错误
			assert.Contains(t, err.Error(), "channel")
		}

		// 验证消息被保存
		assert.NotZero(t, message.ID)
	})

	t.Run("GetServiceStats_Success", func(t *testing.T) {
		// 获取服务统计信息
		stats, err := messageSender.GetServiceStats(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, stats)
		assert.NotNil(t, stats.QueueStats)
		assert.NotNil(t, stats.ChannelStats)
		assert.NotNil(t, stats.ProcessorStats)
	})

	t.Run("ChannelManager_Operations", func(t *testing.T) {
		channelManager := messageSender.GetChannelManager()

		// 测试获取所有渠道
		channels := channelManager.GetAllChannels()
		assert.GreaterOrEqual(t, len(channels), 1)

		// 测试根据类型获取渠道
		emailChannels := channelManager.GetChannelsByType(model.ChannelTypeEmail)
		assert.GreaterOrEqual(t, len(emailChannels), 1)

		// 测试获取渠道统计
		channelStats, err := channelManager.GetAllChannelStats(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, channelStats)
	})
}

func TestChannelFactory(t *testing.T) {
	factory := channels.NewDefaultChannelFactory()

	t.Run("GetSupportedTypes", func(t *testing.T) {
		types := factory.GetSupportedTypes()
		assert.Contains(t, types, model.ChannelTypeEmail)
		assert.Contains(t, types, model.ChannelTypeSMS)
		assert.Contains(t, types, model.ChannelTypeWebhook)
	})

	t.Run("ValidateConfig_Email", func(t *testing.T) {
		validConfig := map[string]interface{}{
			"host":     "smtp.gmail.com",
			"username": "test@gmail.com",
			"password": "password",
		}

		err := factory.ValidateConfig(model.ChannelTypeEmail, validConfig)
		assert.NoError(t, err)

		invalidConfig := map[string]interface{}{
			"host": "smtp.gmail.com",
			// 缺少必需字段
		}

		err = factory.ValidateConfig(model.ChannelTypeEmail, invalidConfig)
		assert.Error(t, err)
	})

	t.Run("ValidateConfig_SMS", func(t *testing.T) {
		validConfig := map[string]interface{}{
			"provider":   "aliyun",
			"access_key": "test-key",
			"secret_key": "test-secret",
		}

		err := factory.ValidateConfig(model.ChannelTypeSMS, validConfig)
		assert.NoError(t, err)

		invalidConfig := map[string]interface{}{
			"provider": "unsupported",
		}

		err = factory.ValidateConfig(model.ChannelTypeSMS, invalidConfig)
		assert.Error(t, err)
	})

	t.Run("ValidateConfig_Webhook", func(t *testing.T) {
		validConfig := map[string]interface{}{
			"url": "https://api.example.com/webhook",
		}

		err := factory.ValidateConfig(model.ChannelTypeWebhook, validConfig)
		assert.NoError(t, err)

		invalidConfig := map[string]interface{}{
			"method": "INVALID",
		}

		err = factory.ValidateConfig(model.ChannelTypeWebhook, invalidConfig)
		assert.Error(t, err)
	})

	t.Run("CreateChannel_Email", func(t *testing.T) {
		channelConfig := &model.Channel{
			Type: model.ChannelTypeEmail,
			Name: "Test Email",
			AuthConfig: map[string]interface{}{
				"host":     "smtp.gmail.com",
				"port":     587,
				"username": "test@gmail.com",
				"password": "password",
				"from":     "test@gmail.com",
				"use_tls":  true,
			},
		}

		channel, err := factory.CreateChannel(channelConfig)
		assert.NoError(t, err)
		assert.NotNil(t, channel)
		assert.Equal(t, model.ChannelTypeEmail, channel.GetType())
	})
}
