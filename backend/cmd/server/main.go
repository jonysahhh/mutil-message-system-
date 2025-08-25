package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"multi-message-system/internal/config"
	"multi-message-system/internal/database"
	"multi-message-system/internal/logger"
	"multi-message-system/internal/router"
	"multi-message-system/internal/wire"
	"multi-message-system/pkg/snowflake"

	_ "multi-message-system/cmd/server/docs" // 导入swagger文档
)

// @title 多渠道消息转发系统 API
// @version 1.0
// @description 企业级多渠道消息转发系统的REST API接口文档
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// 加载配置文件
	if err := config.Load(); err != nil {
		panic(err)
	}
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

	// 创建应用程序
	app, err := wire.InitializeApplication(db, rdb)
	if err != nil {
		panic(err)
	}
	// 启动消息发送服务和队列服务
	ctx := context.Background()
	app.Services.MessageSenderService.Start(ctx)
	app.Services.QueueService.Start(ctx)

	// 启动应用程序
	runApp(ctx, config, app)

}

// Start 启动应用程序
func runApp(ctx context.Context, config config.Config, app *wire.Application) {

	// 创建路由
	r := router.NewRouter(app.Handlers, app.Middlewares)
	// 创建HTTP服务器
	port := config.Server.Port
	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// 启动服务器
	go func() {
		logger.Info("Starting server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server: %v", err)
		}
	}()

	logger.Info("Application started successfully")

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")

}
