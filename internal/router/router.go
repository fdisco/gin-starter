package router

import (
	"ginstarter/internal/handler"
	"ginstarter/internal/middleware"
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "ginstarter/docs" // 导入 swagger docs
)

// NewRouter 创建并配置路由
func NewRouter() *gin.Engine {
	// 使用自定义的 Recovery 中间件
	r := gin.New()
	r.Use(middleware.Recovery())     // 全局错误恢复
	r.Use(middleware.ErrorHandler()) // 统一错误处理
	r.Use(middleware.RequestLog())   // 请求日志

	// 全局中间件：添加通用信息
	r.Use(func(c *gin.Context) {
		c.Set("now", time.Now().Format("2006-01-02 15:04:05"))
		c.Next()
	})

	// ========== Swagger 文档路由 ==========
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ========== 基础路由 ==========
	r.GET("/ping", handler.PingHandler)
	r.GET("/hello", handler.HelloHandler)

	// ========== 认证路由（不需要 JWT）==========
	auth := r.Group("/auth")
	{
		auth.POST("/login", handler.LoginHandler)
		auth.POST("/register", handler.RegisterHandler)
		auth.POST("/refresh", handler.RefreshTokenHandler)
	}

	// ========== 需要 JWT 认证的路由 ==========
	api := r.Group("/api/v1")
	api.Use(middleware.JWTAuth())
	{
		// 用户信息
		api.GET("/user/profile", handler.GetProfileHandler)

		// 其他需要认证的 API 可以在这里添加
		// api.GET("/users", handler.GetUsers)
		// api.POST("/orders", handler.CreateOrder)
	}

	// ========== 管理员路由（需要 JWT + 管理员权限）==========
	admin := r.Group("/admin")
	admin.Use(middleware.JWTAuth())
	admin.Use(middleware.AdminAuth())
	{
		admin.GET("/dashboard", handler.AdminOnlyHandler)
	}

	// ========== 响应示例路由 ==========
	demo := r.Group("/demo")
	{
		demo.GET("/error", handler.ErrorDemoHandler)
		demo.GET("/page", handler.PageDemoHandler)
		demo.GET("/raw", handler.RawDemoHandler)

		// Redis 示例
		redis := demo.Group("/redis")
		{
			redis.POST("/set", handler.RedisDemoSetHandler)
			redis.GET("/get", handler.RedisDemoGetHandler)
			redis.DELETE("/del", handler.RedisDemoDelHandler)
			redis.GET("/stats", handler.RedisDemoStatsHandler)
		}

		// RabbitMQ 示例
		rabbitmq := demo.Group("/rabbitmq")
		{
			rabbitmq.POST("/send", handler.RabbitMQDemoSendHandler)
			rabbitmq.POST("/exchange", handler.RabbitMQDemoExchangeHandler)
			rabbitmq.POST("/consume", handler.RabbitMQDemoConsumeHandler)
			rabbitmq.GET("/stats", handler.RabbitMQDemoStatsHandler)
		}
	}

	// ========== 错误处理测试路由 ==========
	test := r.Group("/test")
	{
		test.GET("/panic", handler.PanicDemoHandler)
		test.GET("/panic-msg", handler.PanicWithMsgDemoHandler)
		test.GET("/abort", handler.ErrorAbortDemoHandler)
		test.GET("/bind", handler.BindErrorDemoHandler)
	}

	// 404 处理
	r.NoRoute(func(c *gin.Context) {
		logger.Warnf("Route not found: %s %s", c.Request.Method, c.Request.URL.Path)
		response.ErrorWithCode(c, 404, "route not found")
	})

	return r
}
