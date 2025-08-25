package receiver

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"multi-message-system/internal/logger"
	"multi-message-system/internal/model"
	"multi-message-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// WebSocketReceiver WebSocket消息接收器
type WebSocketReceiver struct {
	messageService *service.MessageService
	queueService   *service.QueueService
	upgrader       websocket.Upgrader
	clients        map[string]*WebSocketClient
	clientsMutex   sync.RWMutex
}

// WebSocketClient WebSocket客户端
type WebSocketClient struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan []byte
	Receiver *WebSocketReceiver
}

// WebSocketMessage WebSocket消息格式
type WebSocketMessage struct {
	Type      string                 `json:"type"`
	RequestID string                 `json:"request_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// NewWebSocketReceiver 创建WebSocket接收器
func NewWebSocketReceiver(messageService *service.MessageService, queueService *service.QueueService) *WebSocketReceiver {
	return &WebSocketReceiver{
		messageService: messageService,
		queueService:   queueService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				//TODO  在生产环境中应该检查Origin
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		clients: make(map[string]*WebSocketClient),
	}
}

// HandleWebSocket 处理WebSocket连接
// @Summary WebSocket消息接收
// @Description 通过WebSocket接收实时消息
// @Tags 消息接收
// @Router /api/v1/ws/messages [get]
func (r *WebSocketReceiver) HandleWebSocket(c *gin.Context) {
	conn, err := r.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("Failed to upgrade websocket connection: %v", err)
		return
	}

	clientID := uuid.New().String()
	client := &WebSocketClient{
		ID:       clientID,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Receiver: r,
	}

	r.clientsMutex.Lock()
	r.clients[clientID] = client
	r.clientsMutex.Unlock()

	logger.Info("WebSocket client connected: %s", clientID)

	// 发送连接成功消息
	welcomeMsg := WebSocketMessage{
		Type:      "connected",
		RequestID: clientID,
		Data: map[string]interface{}{
			"client_id": clientID,
			"message":   "Connected successfully",
		},
		Timestamp: time.Now(),
	}
	client.SendMessage(welcomeMsg)

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// readPump 读取消息
func (c *WebSocketClient) readPump() {
	defer func() {
		c.Receiver.unregisterClient(c.ID)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512 * 1024) // 512KB
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, messageBytes, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("WebSocket error: %v", err)
			}
			break
		}

		var wsMsg WebSocketMessage
		if err := json.Unmarshal(messageBytes, &wsMsg); err != nil {
			logger.Error("Failed to unmarshal websocket message: %v", err)
			c.SendError("Invalid message format", wsMsg.RequestID)
			continue
		}

		c.handleMessage(wsMsg)
	}
}

// writePump 写入消息
func (c *WebSocketClient) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				logger.Error("Failed to write websocket message: %v", err)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage 处理接收到的消息
func (c *WebSocketClient) handleMessage(wsMsg WebSocketMessage) {
	switch wsMsg.Type {
	case "send_message":
		c.handleSendMessage(wsMsg)
	case "ping":
		c.SendMessage(WebSocketMessage{
			Type:      "pong",
			RequestID: wsMsg.RequestID,
			Timestamp: time.Now(),
		})
	default:
		c.SendError("Unknown message type", wsMsg.RequestID)
	}
}

// handleSendMessage 处理发送消息请求
func (c *WebSocketClient) handleSendMessage(wsMsg WebSocketMessage) {
	// 解析消息请求
	data, _ := json.Marshal(wsMsg.Data)
	var req model.MessageRequest
	if err := json.Unmarshal(data, &req); err != nil {
		logger.Error("Failed to parse message request: %v", err)
		c.SendError("Invalid message request format", wsMsg.RequestID)
		return
	}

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
		RequestID:   wsMsg.RequestID,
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
		message.Source = "websocket"
	}

	// 预处理消息
	httpReceiver := &HTTPReceiver{
		messageService: c.Receiver.messageService,
		queueService:   c.Receiver.queueService,
	}
	if err := httpReceiver.preprocessMessage(context.Background(), message, req.Variables); err != nil {
		logger.Error("Failed to preprocess message: %v", err)
		c.SendError(err.Error(), wsMsg.RequestID)
		return
	}

	// 保存消息
	if err := c.Receiver.messageService.CreateMessage(context.Background(), message); err != nil {
		logger.Error("Failed to create message: %v", err)
		c.SendError("Failed to create message", wsMsg.RequestID)
		return
	}

	// 加入队列
	if err := c.Receiver.queueService.EnqueueMessage(context.Background(), message); err != nil {
		logger.Error("Failed to enqueue message: %v", err)
		message.MarkAsFailed("Failed to enqueue message")
		c.Receiver.messageService.UpdateMessage(context.Background(), message)
		c.SendError("Failed to enqueue message", wsMsg.RequestID)
		return
	}

	// 发送成功响应
	response := WebSocketMessage{
		Type:      "message_received",
		RequestID: wsMsg.RequestID,
		Data: map[string]interface{}{
			"message_id": message.ID,
			"status":     string(message.Status),
			"created_at": message.CreatedAt,
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(response)

	logger.Info("WebSocket message received successfully: %d", message.ID)
}

// SendMessage 发送消息给客户端
func (c *WebSocketClient) SendMessage(msg WebSocketMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		logger.Error("Failed to marshal websocket message: %v", err)
		return
	}

	select {
	case c.Send <- data:
	default:
		close(c.Send)
	}
}

// SendError 发送错误消息
func (c *WebSocketClient) SendError(errorMsg, requestID string) {
	response := WebSocketMessage{
		Type:      "error",
		RequestID: requestID,
		Data: map[string]interface{}{
			"error": errorMsg,
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(response)
}

// unregisterClient 注销客户端
func (r *WebSocketReceiver) unregisterClient(clientID string) {
	r.clientsMutex.Lock()
	defer r.clientsMutex.Unlock()

	if client, exists := r.clients[clientID]; exists {
		close(client.Send)
		delete(r.clients, clientID)
		logger.Info("WebSocket client disconnected: %s", clientID)
	}
}

// BroadcastMessage 广播消息给所有客户端
func (r *WebSocketReceiver) BroadcastMessage(msg WebSocketMessage) {
	r.clientsMutex.RLock()
	defer r.clientsMutex.RUnlock()

	for _, client := range r.clients {
		client.SendMessage(msg)
	}
}

// GetConnectedClients 获取连接的客户端数量
func (r *WebSocketReceiver) GetConnectedClients() int {
	r.clientsMutex.RLock()
	defer r.clientsMutex.RUnlock()
	return len(r.clients)
}
