package unit

import (
	"context"
	"errors"
	"testing"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/pkg/channels"
	"multi-message-system/pkg/queue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockChannelManager 模拟渠道管理器
type MockChannelManager struct {
	mock.Mock
}

func (m *MockChannelManager) RegisterChannel(channel channels.Channel) error {
	args := m.Called(channel)
	return args.Error(0)
}

func (m *MockChannelManager) UnregisterChannel(channelID uint) error {
	args := m.Called(channelID)
	return args.Error(0)
}

func (m *MockChannelManager) GetChannel(channelID uint) (channels.Channel, error) {
	args := m.Called(channelID)
	return args.Get(0).(channels.Channel), args.Error(1)
}

func (m *MockChannelManager) GetChannelsByType(channelType model.ChannelType) []channels.Channel {
	args := m.Called(channelType)
	return args.Get(0).([]channels.Channel)
}

func (m *MockChannelManager) GetAllChannels() []channels.Channel {
	args := m.Called()
	return args.Get(0).([]channels.Channel)
}

func (m *MockChannelManager) SendMessage(ctx context.Context, channelID uint, message *model.Message, options *channels.SendOptions) (*channels.SendResult, error) {
	args := m.Called(ctx, channelID, message, options)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*channels.SendResult), args.Error(1)
}

func (m *MockChannelManager) TestChannel(ctx context.Context, channelID uint) error {
	args := m.Called(ctx, channelID)
	return args.Error(0)
}

func (m *MockChannelManager) GetChannelStats(ctx context.Context, channelID uint) (*channels.ChannelStats, error) {
	args := m.Called(ctx, channelID)
	return args.Get(0).(*channels.ChannelStats), args.Error(1)
}

func (m *MockChannelManager) GetAllChannelStats(ctx context.Context) (map[uint]*channels.ChannelStats, error) {
	args := m.Called(ctx)
	return args.Get(0).(map[uint]*channels.ChannelStats), args.Error(1)
}

func (m *MockChannelManager) LoadChannelsFromConfig(configs []*model.Channel) error {
	args := m.Called(configs)
	return args.Error(0)
}

func (m *MockChannelManager) SelectBestChannel(ctx context.Context, channelType model.ChannelType) (channels.Channel, error) {
	args := m.Called(ctx, channelType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(channels.Channel), args.Error(1)
}

func (m *MockChannelManager) GetAvailableChannels(ctx context.Context, channelType model.ChannelType) []channels.Channel {
	args := m.Called(ctx, channelType)
	return args.Get(0).([]channels.Channel)
}

// MockMessageRepository 模拟消息仓库
type MockMessageRepository struct {
	mock.Mock
}

func (m *MockMessageRepository) UpdateStatus(ctx context.Context, messageID string, status model.MessageStatus) error {
	args := m.Called(ctx, messageID, status)
	return args.Error(0)
}

func (m *MockMessageRepository) UpdateMessage(ctx context.Context, message *model.Message) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

func (m *MockMessageRepository) CreateSendRecord(ctx context.Context, record *model.SendRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

// MockChannel 模拟渠道
type MockChannel struct {
	mock.Mock
}

func (m *MockChannel) GetType() model.ChannelType {
	args := m.Called()
	return args.Get(0).(model.ChannelType)
}

func (m *MockChannel) GetName() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockChannel) Send(ctx context.Context, message *model.Message) (*channels.SendResult, error) {
	args := m.Called(ctx, message)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*channels.SendResult), args.Error(1)
}

func (m *MockChannel) Test(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockChannel) GetConfig() *model.Channel {
	args := m.Called()
	return args.Get(0).(*model.Channel)
}

func (m *MockChannel) UpdateConfig(config *model.Channel) error {
	args := m.Called(config)
	return args.Error(0)
}

func (m *MockChannel) IsHealthy(ctx context.Context) bool {
	args := m.Called(ctx)
	return args.Bool(0)
}

func (m *MockChannel) GetStats(ctx context.Context) (*channels.ChannelStats, error) {
	args := m.Called(ctx)
	return args.Get(0).(*channels.ChannelStats), args.Error(1)
}

func (m *MockChannel) GetID() uint {
	args := m.Called()
	return args.Get(0).(uint)
}

func TestMessageProcessor_HandleMessage_Success(t *testing.T) {
	// 设置模拟对象
	mockChannelManager := new(MockChannelManager)
	mockMessageRepo := new(MockMessageRepository)
	// mockChannel := new(MockChannel)

	// 创建消息处理器
	options := &channels.ProcessorOptions{
		MaxRetries:     3,
		RetryDelay:     time.Millisecond * 100,
		ProcessTimeout: time.Second * 5,
	}
	processor := channels.NewMessageProcessor(mockChannelManager, mockMessageRepo, options)

	// 创建测试消息
	message := &model.Message{
		ID:          "12345",
		Content:     "Test message",
		Recipient:   "test@example.com",
		ChannelType: model.ChannelTypeEmail,
		ChannelID:   &[]uint{1}[0],
	}

	queueMessage := &queue.QueueMessage{
		ID:          "test_msg_1",
		Message:     message,
		RetryCount:  0,
		EnqueueTime: time.Now(),
	}

	// 设置期望的调用
	successResult := &channels.SendResult{
		Success:   true,
		MessageID: message.ID,
		ChannelID: 1,
		Duration:  time.Millisecond * 100,
	}

	mockChannelManager.On("SendMessage", mock.Anything, uint(1), message, mock.Anything).Return(successResult, nil)
	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusProcessing).Return(nil)
	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusSuccess).Return(nil)
	mockMessageRepo.On("CreateSendRecord", mock.Anything, mock.Anything).Return(nil)

	// 执行测试
	ctx := context.Background()
	err := processor.HandleMessage(ctx, queueMessage)

	// 验证结果
	assert.NoError(t, err)
	mockChannelManager.AssertExpectations(t)
	mockMessageRepo.AssertExpectations(t)
}

func TestMessageProcessor_HandleMessage_RetrySuccess(t *testing.T) {
	// 设置模拟对象
	mockChannelManager := new(MockChannelManager)
	mockMessageRepo := new(MockMessageRepository)

	// 创建消息处理器
	options := &channels.ProcessorOptions{
		MaxRetries:     2,
		RetryDelay:     time.Millisecond * 10, // 短延迟用于测试
		ProcessTimeout: time.Second * 5,
	}
	processor := channels.NewMessageProcessor(mockChannelManager, mockMessageRepo, options)

	// 创建测试消息
	message := &model.Message{
		ID:          "12345",
		Content:     "Test message",
		Recipient:   "test@example.com",
		ChannelType: model.ChannelTypeEmail,
		ChannelID:   &[]uint{1}[0],
	}

	queueMessage := &queue.QueueMessage{
		ID:          "test_msg_1",
		Message:     message,
		RetryCount:  0,
		EnqueueTime: time.Now(),
	}

	// 设置期望的调用：第一次失败，第二次成功
	failResult := &channels.SendResult{
		Success:   false,
		MessageID: message.ID,
		ChannelID: 1,
		Duration:  time.Millisecond * 50,
		Error:     "temporary failure",
	}

	successResult := &channels.SendResult{
		Success:   true,
		MessageID: message.ID,
		ChannelID: 1,
		Duration:  time.Millisecond * 100,
	}

	// 第一次调用失败
	mockChannelManager.On("SendMessage", mock.Anything, uint(1), message, mock.Anything).Return(failResult, errors.New("temporary failure")).Once()
	// 第二次调用成功
	mockChannelManager.On("SendMessage", mock.Anything, uint(1), message, mock.Anything).Return(successResult, nil).Once()

	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusProcessing).Return(nil)
	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusSuccess).Return(nil)
	mockMessageRepo.On("CreateSendRecord", mock.Anything, mock.Anything).Return(nil)

	// 执行测试
	ctx := context.Background()
	err := processor.HandleMessage(ctx, queueMessage)

	// 验证结果
	assert.NoError(t, err)
	mockChannelManager.AssertExpectations(t)
	mockMessageRepo.AssertExpectations(t)
}

func TestMessageProcessor_HandleMessage_MaxRetriesExceeded(t *testing.T) {
	// 设置模拟对象
	mockChannelManager := new(MockChannelManager)
	mockMessageRepo := new(MockMessageRepository)

	// 创建消息处理器
	options := &channels.ProcessorOptions{
		MaxRetries:     1,
		RetryDelay:     time.Millisecond * 10,
		ProcessTimeout: time.Second * 5,
	}
	processor := channels.NewMessageProcessor(mockChannelManager, mockMessageRepo, options)

	// 创建测试消息
	message := &model.Message{
		ID:          "12345",
		Content:     "Test message",
		Recipient:   "test@example.com",
		ChannelType: model.ChannelTypeEmail,
		ChannelID:   &[]uint{1}[0],
	}

	queueMessage := &queue.QueueMessage{
		ID:          "test_msg_1",
		Message:     message,
		RetryCount:  0,
		EnqueueTime: time.Now(),
	}

	// 设置期望的调用：所有尝试都失败
	failResult := &channels.SendResult{
		Success:   false,
		MessageID: message.ID,
		ChannelID: 1,
		Duration:  time.Millisecond * 50,
		Error:     "permanent failure",
	}

	// 两次调用都失败
	mockChannelManager.On("SendMessage", mock.Anything, uint(1), message, mock.Anything).Return(failResult, errors.New("permanent failure"))

	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusProcessing).Return(nil)
	mockMessageRepo.On("UpdateStatus", mock.Anything, message.ID, model.MessageStatusFailed).Return(nil)
	mockMessageRepo.On("UpdateMessage", mock.Anything, message).Return(nil)
	mockMessageRepo.On("CreateSendRecord", mock.Anything, mock.Anything).Return(nil)

	// 执行测试
	ctx := context.Background()
	err := processor.HandleMessage(ctx, queueMessage)

	// 验证结果：处理器不应该返回错误（避免重新入队）
	assert.NoError(t, err)
	mockChannelManager.AssertExpectations(t)
	mockMessageRepo.AssertExpectations(t)
}
