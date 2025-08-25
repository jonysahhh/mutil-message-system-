//go:build wireinject
// +build wireinject

package wire

import (
	"multi-message-system/internal/handler"
	"multi-message-system/internal/middleware"
	"multi-message-system/internal/receiver"
	"multi-message-system/internal/repository"
	"multi-message-system/internal/service"
	"multi-message-system/pkg/auth"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ProviderSet 定义所有的Provider集合
var ProviderSet = wire.NewSet(
	// Auth层
	AuthSet,
	// Repository层
	RepositorySet,
	// Service层
	ServiceSet,
	// Handler层
	HandlerSet,
	// 接收器
	ReceiverSet,
	// Middleware层
	MiddlewareSet,
)

// AuthSet Auth层的Provider集合
var AuthSet = wire.NewSet(
	auth.NewJWTManager,
	auth.NewPermissionManager,
	NewPermissionChecker,
)

// NewDefaultPermissionChecker 创建默认权限检查器
func NewPermissionChecker(manager *auth.PermissionManager) auth.PermissionChecker {
	return auth.NewDefaultPermissionChecker(manager)
}

// ReceiverSet 接收器层的Provider集合
var ReceiverSet = wire.NewSet(
	receiver.NewHTTPReceiver,
	receiver.NewWebSocketReceiver,
	receiver.NewFileReceiver,
)

// RepositorySet Repository层的Provider集合
var RepositorySet = wire.NewSet(
	repository.NewUserRepository,
	repository.NewMessageRepository,
	repository.NewChannelRepository,
	repository.NewTemplateRepository,
	repository.NewRoutingRepository,
	repository.NewConfigRepository,
)

// ServiceSet Service层的Provider集合
var ServiceSet = wire.NewSet(
	service.NewMessageSenderService,
	service.NewUserService,
	service.NewMessageService,
	service.NewChannelService,
	service.NewTemplateService,
	service.NewRoutingService,
	service.NewAuthService,
	service.NewConfigService,
	service.NewQueueService,
)

// HandlerSet Handler层的Provider集合
var HandlerSet = wire.NewSet(
	handler.NewUserHandler,
	handler.NewMessageHandler,
	handler.NewChannelHandler,
	handler.NewTemplateHandler,
	handler.NewRoutingHandler,
	handler.NewAuthHandler,
	handler.NewConfigHandler,
	handler.NewSystemHandler,
	handler.NewStatsHandler,
)

// MiddlewareSet Middleware层的Provider集合
var MiddlewareSet = wire.NewSet(
	middleware.NewAuthMiddleware,
)

// Handlers 所有Handler的集合
type Handlers struct {
	UserHandler     *handler.UserHandler
	MessageHandler  *handler.MessageHandler
	ChannelHandler  *handler.ChannelHandler
	TemplateHandler *handler.TemplateHandler
	RoutingHandler  *handler.RoutingHandler
	AuthHandler     *handler.AuthHandler
	ConfigHandler   *handler.ConfigHandler
	SystemHandler   *handler.SystemHandler
	StatsHandler    *handler.StatsHandler

	// 接收器
	HTTPReceiver      *receiver.HTTPReceiver
	WebSocketReceiver *receiver.WebSocketReceiver
	FileReceiver      *receiver.FileReceiver
}

type Middlewares struct {
	Auth *middleware.AuthMiddleware
}

type Services struct {
	QueueService         *service.QueueService
	MessageSenderService *service.MessageSenderService
}

// InitializeHandlers 初始化所有Handler
func InitializeHandlers(db *gorm.DB, rdb *redis.Client) (*Handlers, error) {
	wire.Build(
		ProviderSet,
		// 构造Handlers结构体
		wire.Struct(new(Handlers), "*"),
	)
	return &Handlers{}, nil
}

// Application 应用程序结构
type Application struct {
	Handlers    *Handlers
	Middlewares *Middlewares
	Services    *Services
	DB          *gorm.DB
	Redis       *redis.Client
}

// InitializeApplication 初始化应用程序
func InitializeApplication(db *gorm.DB, rdb *redis.Client) (*Application, error) {
	wire.Build(
		ProviderSet,
		wire.Struct(new(Middlewares), "*"),
		wire.Struct(new(Handlers), "*"),
		wire.Struct(new(Services), "*"),
		wire.Struct(new(Application), "*"),
	)
	return &Application{}, nil
}
