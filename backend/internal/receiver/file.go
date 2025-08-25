package receiver

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// FileReceiver 文件批量导入接收器
type FileReceiver struct {
	messageService  *service.MessageService
	queueService    *service.QueueService
	messageSender   *service.MessageSenderService
	templateService *service.TemplateService
	maxFileSize     int64 // 最大文件大小（字节）
	maxRecords      int   // 最大记录数
}

// NewFileReceiver 创建文件接收器
func NewFileReceiver(messageService *service.MessageService, queueService *service.QueueService, messageSenderService *service.MessageSenderService, templateService *service.TemplateService) *FileReceiver {
	return &FileReceiver{
		messageService:  messageService,
		queueService:    queueService,
		messageSender:   messageSenderService,
		templateService: templateService,
		maxFileSize:     10 * 1024 * 1024, // 10MB
		maxRecords:      1000,             // 1000条记录
	}
}

// ImportMessages 导入消息文件
// @Summary 批量导入消息文件
// @Description 支持CSV和JSON格式的消息文件批量导入
// @Tags 消息接收
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "消息文件"
// @Param format formData string false "文件格式" Enums(csv,json) default(csv)
// @Success 200 {object} model.Response{data=FileImportResponse}
// @Failure 400 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/import [post]
func (r *FileReceiver) ImportMessages(c *gin.Context) {
	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		logger.Error("Failed to get uploaded file: %v", err)
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "No file uploaded"))
		return
	}
	defer file.Close()

	// 检查文件大小
	if header.Size > r.maxFileSize {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400,
			fmt.Sprintf("File too large, maximum size is %d bytes", r.maxFileSize)))
		return
	}

	// 获取文件格式
	format := c.DefaultPostForm("format", "excel")
	if format != "csv" && format != "json" && format != "excel" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Unsupported file format"))
		return
	}

	requestID := uuid.New().String()
	c.Set("request_id", requestID)

	logger.Info("Starting file import: %s, size: %d, format: %s", header.Filename, header.Size, format)

	var messages []model.MessageRequest
	var parseErr error

	// 根据格式解析文件
	switch format {
	case "csv":
		messages, parseErr = r.parseCSVFile(file)
	case "json":
		messages, parseErr = r.parseJSONFile(file)
	case "excel":
		messages, parseErr = r.parseExcelFile(file)
	}

	if parseErr != nil {
		logger.Error("Failed to parse file: %v", parseErr)
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, parseErr.Error()))
		return
	}

	if len(messages) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "No valid messages found in file"))
		return
	}

	if len(messages) > r.maxRecords {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400,
			fmt.Sprintf("Too many records, maximum %d allowed", r.maxRecords)))
		return
	}

	// 处理消息
	results := r.processMessages(c.Request.Context(), messages, requestID, header.Filename)

	response := FileImportResponse{
		RequestID:    requestID,
		Filename:     header.Filename,
		FileSize:     header.Size,
		Format:       format,
		TotalCount:   len(messages),
		SuccessCount: results.SuccessCount,
		FailedCount:  results.FailedCount,
		Results:      results.Results,
		ProcessedAt:  time.Now(),
	}

	logger.Info("File import completed: %s, success: %d, failed: %d",
		header.Filename, results.SuccessCount, results.FailedCount)

	c.JSON(http.StatusOK, model.SuccessResponse(response))
}

// parseCSVFile 解析CSV文件
func (r *FileReceiver) parseCSVFile(file multipart.File) ([]model.MessageRequest, error) {
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // 允许不同数量的字段

	// 读取表头
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV headers: %w", err)
	}
	if err := r.validateTemplateHeaders(headers); err != nil {
		return nil, fmt.Errorf("invalid CSV headers: %w", err)
	}

	// 标准化表头
	headerMap := make(map[string]int)
	for i, header := range headers {
		headerMap[strings.ToLower(strings.TrimSpace(header))] = i
	}

	var messages []model.MessageRequest
	lineNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			logger.Warn("Failed to read CSV line %d: %v", lineNum+1, err)
			lineNum++
			continue
		}

		message, parseErr := r.parseCSVRecord(record, headerMap)
		if parseErr != nil {
			logger.Warn("Failed to parse CSV line %d: %v", lineNum+1, parseErr)
			lineNum++
			continue
		}

		messages = append(messages, message)
		lineNum++
	}

	return messages, nil
}

// parseCSVRecord 解析CSV记录
func (r *FileReceiver) parseCSVRecord(record []string, headerMap map[string]int) (model.MessageRequest, error) {
	var message model.MessageRequest

	// 必填字段
	if idx, exists := headerMap["recipient"]; exists && idx < len(record) {
		message.Recipient = strings.TrimSpace(record[idx])
	}
	if message.Recipient == "" {
		return message, fmt.Errorf("recipient is required")
	}

	if idx, exists := headerMap["channel_type"]; exists && idx < len(record) {
		message.ChannelType = model.ChannelType(strings.TrimSpace(record[idx]))
	}
	if message.ChannelType == "" {
		return message, fmt.Errorf("channel_type is required")
	}

	// 可选字段
	if idx, exists := headerMap["title"]; exists && idx < len(record) {
		message.Title = strings.TrimSpace(record[idx])
	}

	if idx, exists := headerMap["content"]; exists && idx < len(record) {
		message.Content = strings.TrimSpace(record[idx])
	}

	if idx, exists := headerMap["content_type"]; exists && idx < len(record) {
		message.ContentType = model.ContentType(strings.TrimSpace(record[idx]))
	}

	if idx, exists := headerMap["source"]; exists && idx < len(record) {
		message.Source = strings.TrimSpace(record[idx])
	}

	if idx, exists := headerMap["priority"]; exists && idx < len(record) {
		message.Priority = model.Priority(strings.TrimSpace(record[idx]))
	}

	if idx, exists := headerMap["channel_id"]; exists && idx < len(record) {
		if channelIDStr := strings.TrimSpace(record[idx]); channelIDStr != "" {
			if channelID, err := strconv.ParseUint(channelIDStr, 10, 32); err == nil {
				id := uint(channelID)
				message.ChannelID = &id
			}
		}
	}

	if idx, exists := headerMap["template_id"]; exists && idx < len(record) {
		if templateIDStr := strings.TrimSpace(record[idx]); templateIDStr != "" {
			if templateID, err := strconv.ParseUint(templateIDStr, 10, 32); err == nil {
				id := uint(templateID)
				message.TemplateID = &id
			}
		}
	}

	// 解析元数据（JSON格式）
	if idx, exists := headerMap["metadata"]; exists && idx < len(record) {
		if metadataStr := strings.TrimSpace(record[idx]); metadataStr != "" {
			var metadata map[string]interface{}
			if err := json.Unmarshal([]byte(metadataStr), &metadata); err == nil {
				message.Metadata = metadata
			}
		}
	}

	// 解析变量（JSON格式）
	if idx, exists := headerMap["variables"]; exists && idx < len(record) {
		if variablesStr := strings.TrimSpace(record[idx]); variablesStr != "" {
			var variables map[string]interface{}
			if err := json.Unmarshal([]byte(variablesStr), &variables); err == nil {
				message.Variables = variables
			}
		}
	}

	return message, nil
}

// parseJSONFile 解析JSON文件
func (r *FileReceiver) parseJSONFile(file multipart.File) ([]model.MessageRequest, error) {
	decoder := json.NewDecoder(file)

	// 尝试解析为数组
	var messages []model.MessageRequest
	if err := decoder.Decode(&messages); err != nil {
		// 如果不是数组，尝试解析为单个对象
		file.Seek(0, 0) // 重置文件指针
		decoder = json.NewDecoder(file)

		var singleMessage model.MessageRequest
		if err := decoder.Decode(&singleMessage); err != nil {
			return nil, fmt.Errorf("failed to parse JSON file: %w", err)
		}
		messages = []model.MessageRequest{singleMessage}
	}

	return messages, nil
}

// parseExcelFile 解析Excel文件
func (r *FileReceiver) parseExcelFile(file multipart.File) ([]model.MessageRequest, error) {
	reader, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Excel file: %w", err)
	}

	sheetName := reader.GetSheetName(0)
	rows, err := reader.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to get rows: %w", err)
	}

	if err := r.validateTemplateHeaders(rows[0]); err != nil {
		return nil, fmt.Errorf("invalid Excel headers: %w", err)
	}

	var messages []model.MessageRequest
	for i := 1; i < len(rows); i++ {
		message, err := r.parseExcelRecord(rows[i])
		if err != nil {
			return nil, fmt.Errorf("failed to parse Excel record: %w", err)
		}
		messages = append(messages, message)
	}

	return messages, nil
}

func (r *FileReceiver) validateTemplateHeaders(headers []string) error {
	requiredHeaders := []string{"recipient", "channel_type", "title", "content", "content_type", "source", "priority", "channel_id", "template_id", "metadata", "variables"}
	for _, header := range requiredHeaders {
		if !slices.Contains(headers, strings.ToLower(header)) {
			return fmt.Errorf("missing required header: %s", header)
		}
	}
	return nil
}

// parseExcelRecord 解析Excel记录
func (r *FileReceiver) parseExcelRecord(row []string) (model.MessageRequest, error) {
	var message model.MessageRequest

	message.Recipient = strings.TrimSpace(row[0])
	message.ChannelType = model.ChannelType(strings.TrimSpace(row[1]))
	message.Title = strings.TrimSpace(row[2])
	message.Content = strings.TrimSpace(row[3])
	message.ContentType = model.ContentType(strings.TrimSpace(row[4]))
	message.Source = strings.TrimSpace(row[5])
	message.Priority = model.Priority(strings.TrimSpace(row[6]))

	channelID, err := strconv.ParseUint(strings.TrimSpace(row[7]), 10, 32)
	if err != nil {
		return message, fmt.Errorf("invalid channel_id: %w", err)
	}
	cid := uint(channelID)
	message.ChannelID = &cid

	templateID, err := strconv.ParseUint(strings.TrimSpace(row[8]), 10, 32)
	if err != nil {
		return message, fmt.Errorf("invalid template_id: %w", err)
	}
	tid := uint(templateID)
	message.TemplateID = &tid

	metadata := map[string]interface{}{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(row[9])), &metadata); err != nil {
		return message, fmt.Errorf("invalid metadata: %w", err)
	}
	message.Metadata = metadata

	variables := map[string]interface{}{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(row[10])), &variables); err != nil {
		return message, fmt.Errorf("invalid variables: %w", err)
	}
	message.Variables = variables

	return message, nil
}

// processMessages 处理消息列表
func (r *FileReceiver) processMessages(ctx context.Context, messages []model.MessageRequest, requestID, filename string) *ProcessResult {
	var results []FileImportResult
	successCount := 0
	failedCount := 0

	for i, msgReq := range messages {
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
		}

		// 设置默认值
		if message.ContentType == "" {
			message.ContentType = model.ContentTypeText
		}
		if message.Priority == "" {
			message.Priority = model.PriorityMedium
		}
		if message.Source == "" {
			message.Source = "file_import"
		}

		// 添加文件信息到元数据
		if message.Metadata == nil {
			message.Metadata = make(map[string]interface{})
		}
		message.Metadata["import_file"] = filename
		message.Metadata["import_line"] = i + 1

		result := FileImportResult{
			Line:      i + 1,
			RequestID: message.RequestID,
		}

		// 预处理消息
		httpReceiver := &HTTPReceiver{
			messageService:  r.messageService,
			queueService:    r.queueService,
			templateService: r.templateService,
		}
		if err := httpReceiver.preprocessMessage(ctx, message, msgReq.Variables); err != nil {
			result.Success = false
			result.Error = err.Error()
			results = append(results, result)
			failedCount++
			continue
		}

		// 保存消息
		if err := r.messageService.CreateMessage(ctx, message); err != nil {
			result.Success = false
			result.Error = "Failed to create message"
			results = append(results, result)
			failedCount++
			continue
		}

		// 加入队列
		if err := r.messageSender.SendMessage(ctx, message); err != nil {
			message.MarkAsFailed("Failed to enqueue message")
			r.messageService.UpdateMessage(ctx, message)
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

	return &ProcessResult{
		SuccessCount: successCount,
		FailedCount:  failedCount,
		Results:      results,
	}
}

// ProcessResult 处理结果
type ProcessResult struct {
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
	Results      []FileImportResult `json:"results"`
}

// FileImportResponse 文件导入响应
type FileImportResponse struct {
	RequestID    string             `json:"request_id"`
	Filename     string             `json:"filename"`
	FileSize     int64              `json:"file_size"`
	Format       string             `json:"format"`
	TotalCount   int                `json:"total_count"`
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
	Results      []FileImportResult `json:"results"`
	ProcessedAt  time.Time          `json:"processed_at"`
}

// FileImportResult 文件导入结果
type FileImportResult struct {
	Line      int    `json:"line"`
	Success   bool   `json:"success"`
	MessageID string `json:"message_id,omitempty"`
	Status    string `json:"status,omitempty"`
	RequestID string `json:"request_id"`
	Error     string `json:"error,omitempty"`
}

// DownloadImportTemplate 下载导入模板
// @Summary 下载批量导入消息模板
// @Description 下载支持CSV和Excel格式的消息导入模板文件，包含示例数据
// @Tags 消息接收
// @Produce application/octet-stream
// @Param format query string false "文件格式" Enums(excel,csv) default(excel)
// @Success 200 {file} file "模板文件"
// @Failure 400 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /api/v1/messages/import/template [get]
func (r *FileReceiver) DownloadImportTemplate(c *gin.Context) {
	format := c.DefaultQuery("format", "excel")

	headers := []string{
		"recipient", "channel_type", "title", "content", "content_type",
		"source", "priority", "channel_id", "template_id", "metadata", "variables",
	}

	exampleRow := []string{
		"user@example.com", "email", "Your Order Confirmation", "Hello {{.name}}, your order {{.order_id}} has been shipped.", "text",
		"api", "high", "", "101", `{"source":"web","campaign":"q1_promo"}`,
		`{"name":"John Doe","order_id":"ORD12345"}`,
	}

	var fileBuffer *bytes.Buffer
	var err error
	var contentType string
	var filename string

	switch format {
	case "excel":
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		filename = "template.xlsx"
		fileBuffer, err = r.generateExcelTemplate(headers, exampleRow)
	case "csv":
		contentType = "text/csv"
		filename = "template.csv"
		fileBuffer, err = r.generateCSVTemplate(headers, exampleRow)
	default:
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(400, "Unsupported format. Please use 'excel' or 'csv'."))
		return
	}

	if err != nil {
		logger.Error("Failed to generate template file: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(500, "Failed to generate template file"))
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, contentType, fileBuffer.Bytes())
}

// generateExcelTemplate 生成Excel模板文件
func (r *FileReceiver) generateExcelTemplate(headers []string, exampleRow []string) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Messages"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, err
	}

	// Write headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// Write example row
	for i, value := range exampleRow {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sheetName, cell, value)
	}

	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1") // Delete default sheet

	return f.WriteToBuffer()
}

// generateCSVTemplate 生成CSV模板文件
func (r *FileReceiver) generateCSVTemplate(headers []string, exampleRow []string) (*bytes.Buffer, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	// Write headers
	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	// Write example row
	if err := writer.Write(exampleRow); err != nil {
		return nil, err
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return &buffer, nil
}
