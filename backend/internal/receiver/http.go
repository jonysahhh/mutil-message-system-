package receiver

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// HTTPReceiver HTTP消息接收器
type HTTPReceiver struct {
	messageService  *service.MessageService
	queueService    *service.QueueService
	messageSender   *service.MessageSenderService
	templateService *service.TemplateService
}

// NewHTTPReceiver 创建HTTP接收器
func NewHTTPReceiver(messageService *service.MessageService, queueService *service.QueueService, messageSender *service.MessageSenderService, templateService *service.TemplateService) *HTTPReceiver {
	return &HTTPReceiver{
		messageService:  messageService,
		queueService:    queueService,
		messageSender:   messageSender,
		templateService: templateService,
	}
}

// ReceiveMessage 接收单条消息
// @Summary 接收单条消息
// @Description 通过HTTP API接收单条消息并加入处理队列
// @Tags 消息接收
// @Accept json
// @Produce json
// @Param message body model.MessageRequest true "消息内容"
// @Success 200 {object} model.Response{data=MessageReceiveResponse}
// @Failure 400 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages [post]
func (r *HTTPReceiver) ReceiveMessage(c *gin.Context) {
	var req model.MessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind message request: %v", err)
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	// 生成请求ID
	requestID := uuid.New().String()
	c.Set("request_id", requestID)

	// 创建消息
	message := &model.Message{
		Title:       req.Title,
		Content:     req.Content,
		ContentType: req.ContentType,
		Recipient:   req.Recipient,
		ChannelType: req.ChannelType,
		ChannelID:   req.ChannelID,
		TemplateID:  req.TemplateID,
		Source:      req.Source,
		Priority:    req.Priority,
		ScheduledAt: req.ScheduledAt,
		Metadata:    req.Metadata,
		RequestID:   requestID,
		APIVersion:  "v1",
		ClientIP:    c.ClientIP(),
	}

	// 设置默认值
	if message.ContentType == "" {
		message.ContentType = model.ContentTypeText
	}
	if message.Priority == "" {
		message.Priority = model.PriorityDefault
	}
	if message.Source == "" {
		message.Source = "http_api"
	}

	// 预处理消息
	if err := r.preprocessMessage(c, message, req.Variables); err != nil {
		logger.Error("Failed to preprocess message: %v", err)
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, err.Error()))
		return
	}

	// 保存消息到数据库
	if err := r.messageService.CreateMessage(c, message); err != nil {
		logger.Error("Failed to create message: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to create message"))
		return
	}
	if req.Sync {
		err := r.messageSender.SendMessageSync(c, message)
		if err != nil {
			logger.Error("Failed to send message: %v", err)
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to send message"))
			return
		}
	} else {
		if err := r.messageSender.SendMessage(c, message); err != nil {
			logger.Error("Failed to send message: %v", err)
			c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to send message"))
			return
		}
	}

	response := &MessageReceiveResponse{
		MessageID: message.ID,
		Status:    string(message.Status),
		RequestID: requestID,
		CreatedAt: message.CreatedAt,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// ReceiveBatchMessages 批量接收消息
// @Summary 批量接收消息
// @Description 通过HTTP API批量接收消息并加入处理队列
// @Tags 消息接收
// @Accept json
// @Produce json
// @Param messages body BatchMessageRequest true "批量消息内容"
// @Success 200 {object} model.Response{data=BatchMessageReceiveResponse}
// @Failure 400 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/batch [post]
func (r *HTTPReceiver) ReceiveBatchMessages(c *gin.Context) {
	var req BatchMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind batch message request: %v", err)
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "No messages provided"))
		return
	}

	if len(req.Messages) > 100 { // 限制批量大小
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Too many messages, maximum 100 allowed"))
		return
	}

	requestID := uuid.New().String()
	c.Set("request_id", requestID)

	var results []MessageReceiveResult
	successCount := 0
	failedCount := 0

	for i, msgReq := range req.Messages {
		message := &model.Message{
			Title:       msgReq.Title,
			Content:     msgReq.Content,
			ContentType: msgReq.ContentType,
			Recipient:   msgReq.Recipient,
			ChannelType: msgReq.ChannelType,
			ChannelID:   msgReq.ChannelID,
			TemplateID:  msgReq.TemplateID,
			Source:      msgReq.Source,
			Priority:    msgReq.Priority,
			ScheduledAt: msgReq.ScheduledAt,
			Metadata:    msgReq.Metadata,
			RequestID:   fmt.Sprintf("%s-%d", requestID, i),
			APIVersion:  "v1",
			ClientIP:    c.ClientIP(),
		}

		// 设置默认值
		if message.ContentType == "" {
			message.ContentType = model.ContentTypeText
		}
		if message.Priority == "" {
			message.Priority = model.PriorityDefault
		}
		if message.Source == "" {
			message.Source = "http_api_batch"
		}

		result := MessageReceiveResult{
			Index:     i,
			RequestID: message.RequestID,
		}

		// 预处理消息
		if err := r.preprocessMessage(c, message, msgReq.Variables); err != nil {
			result.Success = false
			result.Error = err.Error()
			results = append(results, result)
			failedCount++
			continue
		}

		// 保存消息
		if err := r.messageService.CreateMessage(context.Background(), message); err != nil {
			result.Success = false
			result.Error = "Failed to create message"
			results = append(results, result)
			failedCount++
			continue
		}

		// 加入队列 批量只支持异步发送
		if err := r.queueService.EnqueueMessage(context.Background(), message); err != nil {
			result.Success = false
			result.Error = "Failed to enqueue message"
			results = append(results, result)
			failedCount++
			continue
		}

		result.Success = true
		result.MessageID = message.ID
		result.Status = string(message.Status)
		results = append(results, result)
		successCount++
	}

	logger.Info("Batch messages processed: %d success, %d failed", successCount, failedCount)

	response := BatchMessageReceiveResponse{
		RequestID:    requestID,
		TotalCount:   len(req.Messages),
		SuccessCount: successCount,
		FailedCount:  failedCount,
		Results:      results,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// preprocessMessage 预处理消息
func (r *HTTPReceiver) preprocessMessage(ctx context.Context, message *model.Message, variables map[string]interface{}) error {
	// 验证必填字段
	if message.Recipient == "" {
		return fmt.Errorf("recipient is required")
	}
	if message.Content == "" && message.TemplateID == nil {
		return fmt.Errorf("content or template_id is required")
	}

	// 如果使用模板，渲染模板内容
	if message.TemplateID != nil && *message.TemplateID != 0 && variables != nil {
		// 渲染模板内容
		renderResult, err := r.templateService.RenderTemplate(ctx, *message.TemplateID, variables)
		if err != nil {
			return fmt.Errorf("failed to render template: %v", err)
		}

		message.Content = renderResult.Content
	}

	// 设置元数据
	if message.Metadata == nil {
		message.Metadata = make(map[string]interface{})
	}
	message.Metadata["received_at"] = time.Now()
	message.Metadata["receiver"] = "http"

	if variables != nil {
		message.Metadata["variables"] = variables
	}

	return nil
}

// MessageReceiveResponse 消息接收响应
type MessageReceiveResponse struct {
	MessageID string    `json:"message_id"`
	Status    string    `json:"status"`
	RequestID string    `json:"request_id"`
	CreatedAt time.Time `json:"created_at"`
}

// BatchMessageRequest 批量消息请求
type BatchMessageRequest struct {
	Messages []model.MessageRequest `json:"messages" binding:"required"`
}

// BatchMessageReceiveResponse 批量消息接收响应
type BatchMessageReceiveResponse struct {
	RequestID    string                 `json:"request_id"`
	TotalCount   int                    `json:"total_count"`
	SuccessCount int                    `json:"success_count"`
	FailedCount  int                    `json:"failed_count"`
	Results      []MessageReceiveResult `json:"results"`
}

// MessageReceiveResult 消息接收结果
type MessageReceiveResult struct {
	Index     int    `json:"index"`
	Success   bool   `json:"success"`
	MessageID string `json:"message_id,omitempty"`
	Status    string `json:"status,omitempty"`
	RequestID string `json:"request_id"`
	Error     string `json:"error,omitempty"`
}
