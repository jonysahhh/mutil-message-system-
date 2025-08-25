package handler

import (
	"net/http"
	"strconv"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	messageService *service.MessageService
	queueService   *service.QueueService
}

// NewMessageHandler 创建消息处理器
func NewMessageHandler(messageService *service.MessageService, queueService *service.QueueService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
		queueService:   queueService,
	}
}

// GetMessages 获取消息列表
// @Summary 获取消息列表
// @Description 获取系统消息列表，支持分页和过滤
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Param status query string false "消息状态过滤"
// @Param channel_type query string false "渠道类型过滤"
// @Param source query string false "来源过滤"
// @Param recipient query string false "接收者过滤"
// @Param start_time query string false "开始时间过滤 (RFC3339格式)"
// @Param end_time query string false "结束时间过滤 (RFC3339格式)"
// @Success 200 {object} model.Response{data=model.PageResponse}
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	filter := &model.MessageFilter{
		Status:    model.MessageStatus(c.Query("status")),
		Channel:   c.Query("channel_type"),
		Source:    c.Query("source"),
		Recipient: c.Query("recipient"),
		Page:      page,
		Size:      size,
	}

	// 解析时间范围
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			filter.TimeRange = append(filter.TimeRange, startTime)
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			if len(filter.TimeRange) == 0 {
				filter.TimeRange = append(filter.TimeRange, time.Time{})
			}
			if len(filter.TimeRange) == 1 {
				filter.TimeRange = append(filter.TimeRange, endTime)
			} else {
				filter.TimeRange[1] = endTime
			}
		}
	}

	messages, total, err := h.messageService.GetMessages(c.Request.Context(), &service.MessageFilter{
		Status:    filter.Status,
		Channel:   filter.Channel,
		Source:    filter.Source,
		Recipient: filter.Recipient,
		Page:      filter.Page,
		Size:      filter.Size,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get messages"))
		return
	}

	c.JSON(http.StatusOK, model.PagedResponse(messages, total, page, size))
}

// GetMessage 获取消息详情
// @Summary 获取消息详情
// @Description 根据消息ID获取消息详细信息
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param id path string true "消息ID"
// @Success 200 {object} model.Response{data=model.Message}
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/{id} [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
	messageID := c.Param("id")
	if messageID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message ID is required"))
		return
	}

	message, err := h.messageService.GetMessage(c, messageID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Message not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(message))
}

// ResendMessage 重发消息
// @Summary 重发消息
// @Description 重新发送失败的消息
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param id path string true "消息ID"
// @Success 200 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/{id}/resend [post]
func (h *MessageHandler) ResendMessage(c *gin.Context) {
	messageID := c.Param("id")
	if messageID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message ID is required"))
		return
	}

	message, err := h.messageService.GetMessage(c.Request.Context(), messageID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Message not found"))
		return
	}

	// 检查消息状态
	if message.Status != model.MessageStatusFailed {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Only failed messages can be resent"))
		return
	}

	// 重置消息状态
	message.Status = model.MessageStatusPending
	message.RetryCount = 0
	message.ErrorMessage = ""
	message.FailedAt = nil

	if err := h.messageService.UpdateMessage(c.Request.Context(), message); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to update message"))
		return
	}

	// 重新入队
	if err := h.queueService.EnqueueMessage(c.Request.Context(), message); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to enqueue message"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Message queued for resending"}))
}

// CancelMessage 取消消息
// @Summary 取消消息
// @Description 取消待发送的消息
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param id path string true "消息ID"
// @Success 200 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/{id}/cancel [post]
func (h *MessageHandler) CancelMessage(c *gin.Context) {
	messageID := c.Param("id")
	if messageID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message ID is required"))
		return
	}
	if messageID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message ID is required"))
		return
	}

	message, err := h.messageService.GetMessage(c.Request.Context(), messageID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponseWithCode(404, "Message not found"))
		return
	}

	// 检查消息状态
	if message.Status != model.MessageStatusPending && message.Status != model.MessageStatusProcessing {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Only pending or processing messages can be cancelled"))
		return
	}

	// 更新消息状态需要一个取消消息的接口，取消消息后，消息状态为cancelled，并且需要将消息从队列中删除
	//  TODO 伪取消
	//  取消需要在队列中删除，并且需要将消息状态为cancelled，但是需要遍历消息，很损性能
	//  获取在消费消息的时候进行判断但是 没错消费消息都需要判断，损性能 并且极端情况下存在取消失败的情况（在检查状态是pending或processing之后，没来得及写入取消列表，消息就被消费）
	message.Status = model.MessageStatusCancelled
	if err := h.messageService.UpdateMessage(c.Request.Context(), message); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to cancel message"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "Message cancelled successfully"}))
}

// GetMessageStats 获取消息统计
// @Summary 获取消息统计信息
// @Description 获取系统消息的统计信息
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param start_time query string false "开始时间 (RFC3339格式)"
// @Param end_time query string false "结束时间 (RFC3339格式)"
// @Success 200 {object} model.Response{data=model.MessageStats}
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/stats [get]
func (h *MessageHandler) GetMessageStats(c *gin.Context) {

	stats, err := h.messageService.GetMessageStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get message stats"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// DeleteMessage 删除单条消息
// @Summary 删除单条消息
// @Description 根据消息ID删除单条消息
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param id path string true "消息ID"
// @Success 200 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/{id} [delete]
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	messageID := c.Param("id")

	if err := h.messageService.DeleteMessage(c, messageID); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to delete message"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// BatchDeleteMessages 批量删除消息
// @Summary 批量删除消息
// @Description 根据消息ID列表批量删除消息
// @Tags 消息管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body model.BatchDeleteRequest true "消息ID列表"
// @Success 200 {object} model.Response
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/batch/delete [post]
func (h *MessageHandler) BatchDeleteMessages(c *gin.Context) {
	var req model.BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request payload"))
		return
	}

	if err := h.messageService.BatchDeleteMessages(c.Request.Context(), req.MessageIDs); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to batch delete messages"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// GetSendRecords 获取发送记录
// @Summary 获取消息发送记录
// @Description 获取指定消息的发送记录
// @Tags 消息管理
// @Security BearerAuth
// @Produce json
// @Param id path string true "消息ID"
// @Success 200 {object} model.Response{data=[]model.SendRecord}
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/{id}/records [get]
func (h *MessageHandler) GetSendRecords(c *gin.Context) {
	messageID := c.Param("id")
	if messageID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message ID is required"))
		return
	}

	records, err := h.messageService.GetSendRecords(c.Request.Context(), messageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to get send records"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(records))
}

// BatchResendMessages 批量重发消息
// @Summary 批量重发消息
// @Description 批量重发失败的消息
// @Tags 消息管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body BatchResendRequest true "批量重发请求"
// @Success 200 {object} model.Response{data=BatchOperationResult}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/batch/resend [post]
func (h *MessageHandler) BatchResendMessages(c *gin.Context) {
	var req BatchResendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	if len(req.MessageIDs) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message IDs are required"))
		return
	}

	result := &BatchOperationResult{
		TotalCount:   len(req.MessageIDs),
		SuccessCount: 0,
		FailedCount:  0,
		Results:      make([]BatchOperationItem, 0),
	}

	for _, messageID := range req.MessageIDs {
		item := BatchOperationItem{
			MessageID: messageID,
		}

		message, err := h.messageService.GetMessage(c.Request.Context(), messageID)
		if err != nil {
			item.Success = false
			item.Error = "Message not found"
			result.FailedCount++
		} else if message.Status != model.MessageStatusFailed {
			item.Success = false
			item.Error = "Only failed messages can be resent"
			result.FailedCount++
		} else {
			// 重置消息状态
			message.Status = model.MessageStatusPending
			message.RetryCount = 0
			message.ErrorMessage = ""
			message.FailedAt = nil

			if err := h.messageService.UpdateMessage(c.Request.Context(), message); err != nil {
				item.Success = false
				item.Error = "Failed to update message"
				result.FailedCount++
			} else if err := h.queueService.EnqueueMessage(c.Request.Context(), message); err != nil {
				item.Success = false
				item.Error = "Failed to enqueue message"
				result.FailedCount++
			} else {
				item.Success = true
				result.SuccessCount++
			}
		}

		result.Results = append(result.Results, item)
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// BatchCancelMessages 批量取消消息
// @Summary 批量取消消息
// @Description 批量取消待发送的消息
// @Tags 消息管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body BatchCancelRequest true "批量取消请求"
// @Success 200 {object} model.Response{data=BatchOperationResult}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/batch/cancel [post]
func (h *MessageHandler) BatchCancelMessages(c *gin.Context) {
	var req BatchCancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Invalid request format"))
		return
	}

	if len(req.MessageIDs) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Message IDs are required"))
		return
	}

	result := &BatchOperationResult{
		TotalCount:   len(req.MessageIDs),
		SuccessCount: 0,
		FailedCount:  0,
		Results:      make([]BatchOperationItem, 0),
	}

	for _, messageID := range req.MessageIDs {
		item := BatchOperationItem{
			MessageID: messageID,
		}

		message, err := h.messageService.GetMessage(c.Request.Context(), messageID)
		if err != nil {
			item.Success = false
			item.Error = "Message not found"
			result.FailedCount++
		} else if message.Status != model.MessageStatusPending && message.Status != model.MessageStatusProcessing {
			item.Success = false
			item.Error = "Only pending or processing messages can be cancelled"
			result.FailedCount++
		} else {
			message.Status = model.MessageStatusCancelled
			if err := h.messageService.UpdateMessage(c.Request.Context(), message); err != nil {
				item.Success = false
				item.Error = "Failed to cancel message"
				result.FailedCount++
			} else {
				item.Success = true
				result.SuccessCount++
			}
		}

		result.Results = append(result.Results, item)
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// 请求结构体定义

// BatchResendRequest 批量重发请求
type BatchResendRequest struct {
	MessageIDs []string `json:"message_ids" binding:"required"`
}

// BatchCancelRequest 批量取消请求
type BatchCancelRequest struct {
	MessageIDs []string `json:"message_ids" binding:"required"`
}

// BatchOperationResult 批量操作结果
type BatchOperationResult struct {
	TotalCount   int                  `json:"total_count"`
	SuccessCount int                  `json:"success_count"`
	FailedCount  int                  `json:"failed_count"`
	Results      []BatchOperationItem `json:"results"`
}

// BatchOperationItem 批量操作项
type BatchOperationItem struct {
	MessageID string `json:"message_id"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}
