package router

import (
	"multi-message-system/internal/middleware"
	"multi-message-system/internal/wire"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(handlers *wire.Handlers, middlewares *wire.Middlewares) *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(gin.Recovery())
	// 跨域中间件
	r.Use(middleware.CORSMiddleware())
	// 详细请求参数日志中间件
	r.Use(middleware.RequestParamsLoggingMiddleware())
	// 日志中间件
	r.Use(middleware.LoggingMiddleware())
	// 限流中间件
	r.Use(middleware.APIRateLimitMiddleware())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "multi-message-system"})
	})

	// API文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 路由组
	v1 := r.Group("/api/v1")

	// 认证相关路由（无需认证）
	auth := v1.Group("/auth")
	{
		auth.POST("/login", handlers.UserHandler.Login)
		auth.POST("/logout", middlewares.Auth.RequireAuth(), handlers.UserHandler.Logout)
		auth.POST("/refresh", middlewares.Auth.RequireAuth(), handlers.UserHandler.RefreshToken)
	}

	// 消息接收路由（无需认证，但可能需要API密钥）
	messages := v1.Group("/messages")
	{
		// 单条消息发送
		messages.POST("", handlers.HTTPReceiver.ReceiveMessage)
		// 批量消息发送
		messages.POST("/batch", handlers.HTTPReceiver.ReceiveBatchMessages)
		// 文件导入
		messages.POST("/import", handlers.FileReceiver.ImportMessages)
		// 下载导入模板
		messages.GET("/import/template", handlers.FileReceiver.DownloadImportTemplate)

		// 需要认证的消息管理路由
		authenticated := messages.Group("")
		authenticated.Use(middlewares.Auth.RequireAuth())
		authenticated.Use(middlewares.Auth.RequirePermission("message", "read"))
		{
			authenticated.GET("", handlers.MessageHandler.GetMessages)
			authenticated.GET("/:id", handlers.MessageHandler.GetMessage)
			authenticated.GET("/:id/records", handlers.MessageHandler.GetSendRecords)
			authenticated.GET("/stats", handlers.MessageHandler.GetMessageStats)
		}

		// 需要操作权限的路由
		operations := messages.Group("")
		operations.Use(middlewares.Auth.RequireAuth())
		operations.Use(middlewares.Auth.RequirePermission("message", "update"))
		{
			operations.POST("/:id/resend", handlers.MessageHandler.ResendMessage)
			// operations.POST("/:id/cancel", handlers.MessageHandler.CancelMessage)
			operations.POST("/batch/resend", handlers.MessageHandler.BatchResendMessages)
			// operations.POST("/batch/cancel", handlers.MessageHandler.BatchCancelMessages)
		}

		// 需要删除权限的路由
		deletions := messages.Group("")
		deletions.Use(middlewares.Auth.RequireAuth())
		deletions.Use(middlewares.Auth.RequirePermission("message", "delete"))
		{
			deletions.DELETE("/:id", handlers.MessageHandler.DeleteMessage)
			deletions.POST("/batch/delete", handlers.MessageHandler.BatchDeleteMessages)
		}
	}

	// WebSocket路由
	r.GET("/api/v1/ws/messages", handlers.WebSocketReceiver.HandleWebSocket)

	// 用户管理路由
	users := v1.Group("/users")
	users.Use(middlewares.Auth.RequireAuth())
	{
		// 个人资料管理
		users.GET("/profile", handlers.UserHandler.GetProfile)
		users.PUT("/profile", handlers.UserHandler.UpdateProfile)
		users.PUT("/password", handlers.UserHandler.ChangePassword)

		// 用户管理（需要管理员权限）
		admin := users.Group("")
		admin.Use(middlewares.Auth.RequirePermission("user", "read"))
		{
			admin.GET("", handlers.UserHandler.GetUsers)
			admin.GET("/:id", handlers.UserHandler.GetUser)
		}

		adminWrite := users.Group("")
		adminWrite.Use(middlewares.Auth.RequirePermission("user", "create"))
		{
			adminWrite.POST("", handlers.UserHandler.CreateUser)
		}

		adminUpdate := users.Group("")
		adminUpdate.Use(middlewares.Auth.RequirePermission("user", "update"))
		{
			adminUpdate.PUT("/:id", handlers.UserHandler.UpdateUser)
		}

		adminDelete := users.Group("")
		adminDelete.Use(middlewares.Auth.RequirePermission("user", "delete"))
		{
			adminDelete.DELETE("/:id", handlers.UserHandler.DeleteUser)
		}
	}

	// 渠道管理路由
	if handlers.ChannelHandler != nil {
		channels := v1.Group("/channels")
		channels.Use(middlewares.Auth.RequireAuth())
		{
			// 查看渠道
			read := channels.Group("")
			read.Use(middlewares.Auth.RequirePermission("channel", "read"))
			{
				read.GET("", handlers.ChannelHandler.GetChannels)
				read.GET("/:id", handlers.ChannelHandler.GetChannel)
				read.GET("/types", handlers.ChannelHandler.GetChannelsByType)
			}

			// 创建渠道
			create := channels.Group("")
			create.Use(middlewares.Auth.RequirePermission("channel", "create"))
			{
				create.POST("", handlers.ChannelHandler.CreateChannel)
			}

			// 更新渠道
			update := channels.Group("")
			update.Use(middlewares.Auth.RequirePermission("channel", "update"))
			{
				update.PUT("/:id", handlers.ChannelHandler.UpdateChannel)
				update.POST("/:id/test", handlers.ChannelHandler.TestChannel)
			}

			// 删除渠道
			delete := channels.Group("")
			delete.Use(middlewares.Auth.RequirePermission("channel", "delete"))
			{
				delete.DELETE("/:id", handlers.ChannelHandler.DeleteChannel)
			}
		}
	}

	// 模板管理路由
	if handlers.TemplateHandler != nil {
		templates := v1.Group("/templates")
		templates.Use(middlewares.Auth.RequireAuth())
		{
			// 查看模板
			read := templates.Group("")
			read.Use(middlewares.Auth.RequirePermission("template", "read"))
			{
				read.GET("", handlers.TemplateHandler.GetTemplates)
				read.GET("/:id", handlers.TemplateHandler.GetTemplate)
				read.POST("/preview", handlers.TemplateHandler.PreviewTemplate)
			}

			// 创建模板
			create := templates.Group("")
			create.Use(middlewares.Auth.RequirePermission("template", "create"))
			{
				create.POST("", handlers.TemplateHandler.CreateTemplate)
				create.POST("/:id/clone", handlers.TemplateHandler.CloneTemplate)
			}

			// 更新模板
			update := templates.Group("")
			update.Use(middlewares.Auth.RequirePermission("template", "update"))
			{
				update.PUT("/:id", handlers.TemplateHandler.UpdateTemplate)
				update.POST("/:id/activate", handlers.TemplateHandler.ActivateTemplate)
				update.POST("/:id/deactivate", handlers.TemplateHandler.DeactivateTemplate)
			}

			// 删除模板
			delete := templates.Group("")
			delete.Use(middlewares.Auth.RequirePermission("template", "delete"))
			{
				delete.DELETE("/:id", handlers.TemplateHandler.DeleteTemplate)
			}
		}
	}

	// 路由规则管理
	if handlers.RoutingHandler != nil {
		routing := v1.Group("/routing")
		routing.Use(middlewares.Auth.RequireAuth())
		{
			// 查看路由规则
			read := routing.Group("")
			read.Use(middlewares.Auth.RequirePermission("routing", "read"))
			{
				read.GET("/rules", handlers.RoutingHandler.GetRules)
				read.GET("/rules/:id", handlers.RoutingHandler.GetRule)
			}

			// 创建路由规则
			create := routing.Group("")
			create.Use(middlewares.Auth.RequirePermission("routing", "create"))
			{
				create.POST("/rules", handlers.RoutingHandler.CreateRule)
			}

			// 更新路由规则
			update := routing.Group("")
			update.Use(middlewares.Auth.RequirePermission("routing", "update"))
			{
				update.PUT("/rules/:id", handlers.RoutingHandler.UpdateRule)
				update.POST("/rules/:id/enable", handlers.RoutingHandler.EnableRule)
				update.POST("/rules/:id/disable", handlers.RoutingHandler.DisableRule)
				update.POST("/rules/test", handlers.RoutingHandler.TestRule)
			}

			// 删除路由规则
			delete := routing.Group("")
			delete.Use(middlewares.Auth.RequirePermission("routing", "delete"))
			{
				delete.DELETE("/rules/:id", handlers.RoutingHandler.DeleteRule)
			}
		}
	}

	// 系统管理路由
	if handlers.SystemHandler != nil {
		system := v1.Group("/system")
		system.Use(middlewares.Auth.RequireAuth())
		{
			// 监控信息（操作员权限）
			monitor := system.Group("")
			monitor.Use(middlewares.Auth.RequirePermission("monitor", "read"))
			{
				monitor.GET("/stats", handlers.SystemHandler.GetStats)
				monitor.GET("/health", handlers.SystemHandler.GetHealth)
				monitor.GET("/queues", handlers.SystemHandler.GetQueues)
				monitor.GET("/queues/:name", handlers.SystemHandler.GetQueues)
			}

			// 配置管理（管理员权限）
			permission := system.Group("/config")
			permission.Use(middlewares.Auth.RequirePermission("config", "read"))
			{
				permission.GET("", handlers.SystemHandler.GetConfig)
				permission.GET("/:key", handlers.SystemHandler.GetConfig)
			}

			configWrite := system.Group("/config")
			configWrite.Use(middlewares.Auth.RequirePermission("config", "update"))
			{
				configWrite.PUT("/:key", handlers.SystemHandler.UpdateConfig)
			}
		}
	}
	return r
}
