package channels

import (
	"context"
	"fmt"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/pkg/queue"
	"multi-message-system/pkg/snowflake"
)

// MessageProcessor 消息处理器
type MessageProcessor struct {
	channelManager ChannelManager
	messageRepo    MessageRepository
	options        *ProcessorOptions
}

// MessageRepository 消息仓库接口
type MessageRepository interface {
	UpdateStatus(ctx context.Context, messageID string, status model.MessageStatus) error
	UpdateMessage(ctx context.Context, message *model.Message) error
	CreateSendRecord(ctx context.Context, record *model.SendRecord) error
}

// ProcessorOptions 处理器选项
type ProcessorOptions struct {
	MaxRetries      int           `json:"max_retries"`
	RetryDelay      time.Duration `json:"retry_delay"`
	ProcessTimeout  time.Duration `json:"process_timeout"`
	EnableFallback  bool          `json:"enable_fallback"`
	FallbackChannel uint          `json:"fallback_channel"`
}

// DefaultProcessorOptions 默认处理器选项
func DefaultProcessorOptions() *ProcessorOptions {
	return &ProcessorOptions{
		MaxRetries:     3,
		RetryDelay:     time.Second * 5,
		ProcessTimeout: time.Minute * 5,
		EnableFallback: false,
	}
}

// NewMessageProcessor 创建消息处理器
func NewMessageProcessor(channelManager ChannelManager, messageRepo MessageRepository, options *ProcessorOptions) *MessageProcessor {
	if options == nil {
		options = DefaultProcessorOptions()
	}

	return &MessageProcessor{
		channelManager: channelManager,
		messageRepo:    messageRepo,
		options:        options,
	}
}

// HandleMessage 处理消息
func (p *MessageProcessor) HandleMessage(ctx context.Context, queueMessage *queue.QueueMessage) error {
	message := queueMessage.Message
	if message == nil {
		return fmt.Errorf("queue message contains nil message")
	}

	logger.Info("Processing message %s (channel: %s, recipient: %s)",
		message.ID, message.ChannelType, message.Recipient)

	// 设置处理超时
	processCtx, cancel := context.WithTimeout(ctx, p.options.ProcessTimeout)
	defer cancel()

	// 更新消息状态为处理中
	if err := p.updateMessageStatus(processCtx, message.ID, model.MessageStatusProcessing); err != nil {
		logger.Error("Failed to update message status to processing: %v", err)
	}

	// 选择渠道并发送消息
	result, err := p.processMessage(processCtx, message)

	// 创建发送记录
	if err := p.createSendRecord(processCtx, message, result, err); err != nil {
		logger.Error("Failed to create send record: %v", err)
	}

	// 更新消息状态
	if err != nil {
		// 检查是否可以重试
		if p.canRetry(message, message.RetryCount) {
			logger.Info("Message %s will be retried (attempt %d/%d)",
				message.ID, message.RetryCount+1, p.options.MaxRetries)

			// 等待重试延迟
			time.Sleep(p.options.RetryDelay)

			// 直接重试发送，不重新入队
			retryResult, retryErr := p.processMessage(processCtx, message)
			if retryErr == nil {
				// 重试成功
				processingTime := int(retryResult.Duration.Milliseconds())
				message.MarkAsSuccess(processingTime)
				if updateErr := p.updateMessageStatus(processCtx, message.ID, model.MessageStatusSuccess); updateErr != nil {
					logger.Error("Failed to update message status to success: %v", updateErr)
				}

				// 创建成功的发送记录
				if err := p.createSendRecord(processCtx, message, retryResult, nil); err != nil {
					logger.Error("Failed to create retry send record: %v", err)
				}

				logger.Info("Message %s retry succeeded", message.ID)
				return nil
			}

			// 更新重试次数
			message.RetryCount = message.RetryCount + 1
			if updateErr := p.messageRepo.UpdateMessage(processCtx, message); updateErr != nil {
				logger.Error("Failed to update message retry count: %v", updateErr)
			}

			// 创建失败的重试记录
			if err := p.createSendRecord(processCtx, message, retryResult, retryErr); err != nil {
				logger.Error("Failed to create retry send record: %v", err)
			}

			// 继续检查是否还能重试
			if p.canRetry(message, message.RetryCount) {
				// 递归重试
				return p.HandleMessage(processCtx, queueMessage)
			}

			// 重试失败，使用原始错误
			err = retryErr
		}

		// 超过重试次数，尝试备用渠道
		if p.options.EnableFallback && p.options.FallbackChannel > 0 {
			if fallbackErr := p.tryFallbackChannel(processCtx, message); fallbackErr == nil {
				// 备用渠道成功，直接返回
				return nil
			} else {
				logger.Error("Fallback channel also failed for message %s: %v", message.ID, fallbackErr)
			}
		}

		// 最终失败，标记为失败状态
		message.MarkAsFailed(err.Error())
		if updateErr := p.updateMessageStatus(processCtx, message.ID, model.MessageStatusFailed); updateErr != nil {
			logger.Error("Failed to update message status to failed: %v", updateErr)
		}

		logger.Error("Message %s processing failed after all retries and fallback attempts", message.ID)
		return nil // 不返回错误，避免队列重新入队
	}

	// 发送成功
	processingTime := int(result.Duration.Milliseconds())
	message.MarkAsSuccess(processingTime)
	if err := p.updateMessageStatus(processCtx, message.ID, model.MessageStatusSuccess); err != nil {
		logger.Error("Failed to update message status to success: %v", err)
	}

	logger.Info("Message %s processed successfully via channel %d", message.ID, result.ChannelID)
	return nil
}

// processMessage 处理消息发送
func (p *MessageProcessor) processMessage(ctx context.Context, message *model.Message) (*SendResult, error) {
	// 如果指定了渠道ID，直接使用该渠道
	if message.ChannelID != nil && *message.ChannelID > 0 {
		return p.sendViaChannel(ctx, *message.ChannelID, message)
	}

	// 根据渠道类型选择最佳渠道
	channel, err := p.channelManager.SelectBestChannel(ctx, message.ChannelType)
	if err != nil {
		return nil, fmt.Errorf("failed to select channel for type %s: %w", message.ChannelType, err)
	}

	return p.sendViaChannel(ctx, channel.GetID(), message)
}

// sendViaChannel 通过指定渠道发送消息
func (p *MessageProcessor) sendViaChannel(ctx context.Context, channelID uint, message *model.Message) (*SendResult, error) {
	// 创建发送选项
	options := &SendOptions{
		Timeout:  time.Second * 30,
		Retries:  0, // 在这里不重试，由消息处理器控制重试
		Priority: message.Priority,
		Headers:  make(map[string]string),
		Metadata: make(map[string]interface{}),
	}

	// 添加元数据
	if message.RequestID != "" {
		options.Headers["X-Request-ID"] = message.RequestID
	}
	options.Headers["X-Source"] = message.Source
	options.Metadata["message_id"] = message.ID
	options.Metadata["retry_count"] = message.RetryCount

	// 发送消息
	return p.channelManager.SendMessage(ctx, channelID, message, options)
}

// tryFallbackChannel 尝试备用渠道
func (p *MessageProcessor) tryFallbackChannel(ctx context.Context, message *model.Message) error {
	logger.Info("Trying fallback channel %d for message %s", p.options.FallbackChannel, message.ID)

	result, err := p.sendViaChannel(ctx, p.options.FallbackChannel, message)
	if err != nil {
		return err
	}

	// 创建备用渠道发送记录
	if err := p.createSendRecord(ctx, message, result, nil); err != nil {
		logger.Error("Failed to create fallback send record: %v", err)
	}

	// 更新消息状态为成功
	processingTime := int(result.Duration.Milliseconds())
	message.MarkAsSuccess(processingTime)
	if err := p.updateMessageStatus(ctx, message.ID, model.MessageStatusSuccess); err != nil {
		logger.Error("Failed to update message status after fallback: %v", err)
	}

	logger.Info("Message %s sent successfully via fallback channel %d", message.ID, p.options.FallbackChannel)
	return nil
}

// canRetry 检查是否可以重试
func (p *MessageProcessor) canRetry(message *model.Message, currentRetryCount int) bool {
	// 检查重试次数
	if currentRetryCount >= p.options.MaxRetries {
		return false
	}

	// 检查消息是否过期
	if message.IsExpired() {
		logger.Warn("Message %s is expired, will not retry", message.ID)
		return false
	}

	return true
}

// updateMessageStatus 更新消息状态
func (p *MessageProcessor) updateMessageStatus(ctx context.Context, messageID string, status model.MessageStatus) error {
	return p.messageRepo.UpdateStatus(ctx, messageID, status)
}

// createSendRecord 创建发送记录
func (p *MessageProcessor) createSendRecord(ctx context.Context, message *model.Message, result *SendResult, err error) error {
	record := &model.SendRecord{
		ID:           snowflake.GenerateIDString(),
		MessageID:    message.ID,
		ChannelID:    0, // 默认值
		Status:       string(model.SendRecordStatusFailed),
		AttemptCount: message.RetryCount + 1,
	}

	if result != nil {
		record.ChannelID = result.ChannelID
		record.ResponseCode = result.ResponseCode
		record.ResponseMessage = result.ResponseMsg
		record.ResponseData = result.ResponseData
		processingTime := int(result.Duration.Milliseconds())
		record.ProcessingTime = &processingTime

		if result.Success {
			record.Status = string(model.SendRecordStatusSuccess)
		}
	}

	if err != nil {
		record.ResponseMessage = err.Error()
	}

	return p.messageRepo.CreateSendRecord(ctx, record)
}

// ProcessorStats 处理器统计信息
type ProcessorStats struct {
	ProcessedCount int64     `json:"processed_count"`
	SuccessCount   int64     `json:"success_count"`
	FailedCount    int64     `json:"failed_count"`
	RetryCount     int64     `json:"retry_count"`
	FallbackCount  int64     `json:"fallback_count"`
	AvgProcessTime float64   `json:"avg_process_time"`
	LastProcessAt  time.Time `json:"last_process_at"`
}

// GetStats 获取处理器统计信息
func (p *MessageProcessor) GetStats() *ProcessorStats {
	// 这里应该从实际的统计数据中获取
	// 为了简化，返回空的统计信息
	return &ProcessorStats{
		LastProcessAt: time.Now(),
	}
}
