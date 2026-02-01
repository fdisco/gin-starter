// @title                      Gin Template API
// @version                    1.0.1
// @description               Gin 框架模板项目 API 文档
// @termsOfService            https://github.com/yourname/gin-practice

// @contact.name              API Support
// @contact.url               https://github.com/yourname/gin-practice/issues
// @contact.email             support@example.com

// @license.name              MIT
// @license.url               https://opensource.org/licenses/MIT

// @host                      localhost:8080
// @BasePath                  /
// @schemes                   http https

// @securityDefinitions.apikey Bearer
// @in                         header
// @name                       Authorization
// @description                请在 Authorization 头部以 'Bearer {token}' 的格式传入 JWT Token

// @externalDocs.description  OpenAPI Specification
// @externalDocs.url          https://swagger.io/specification/

package main

import (
	"flag"
	"fmt"
	"ginstarter/config"
	"ginstarter/internal/database"
	"ginstarter/internal/router"
	"ginstarter/pkg/jwt"
	"ginstarter/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// 解析命令行参数
	var env string
	flag.StringVar(&env, "env", "dev", "运行环境: dev 或 prod")
	flag.Parse()

	// 加载配置
	cfg := config.MustLoad(env)

	// 初始化日志模块
	logCfg := &logger.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		Output:     cfg.Log.Output,
		FilePath:   cfg.Log.FilePath,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	}

	if err := logger.Init(logCfg); err != nil {
		panic("failed to init logger: " + err.Error())
	}
	defer logger.Sync()

	logger.Infof("=== Gin Template Server Starting [env: %s] ===", env)
	logger.Infof("Server Mode: %s, Port: %d", cfg.Server.Mode, cfg.Server.Port)
	logger.Infof("Log Level: %s, Format: %s", cfg.Log.Level, cfg.Log.Format)

	// 初始化 JWT
	jwt.Init(&jwt.Config{
		Secret:       cfg.JWT.Secret,
		ExpireHours:  cfg.JWT.ExpireHours,
		RefreshHours: cfg.JWT.RefreshHours,
		Issuer:       cfg.JWT.Issuer,
	})
	logger.Info("JWT initialized successfully")

	// 初始化 MySQL
	if cfg.MySQL.Enabled {
		if err := database.InitMySQL(&cfg.MySQL); err != nil {
			logger.Fatalf("Failed to init MySQL: %v", err)
		}
		defer database.CloseMySQL()
		logger.Info("MySQL initialized successfully")
	} else {
		logger.Info("MySQL is disabled, skipping initialization")
	}

	// 初始化 PostgreSQL
	if cfg.PostgreSQL.Enabled {
		if err := database.InitPostgreSQL(&cfg.PostgreSQL); err != nil {
			logger.Fatalf("Failed to init PostgreSQL: %v", err)
		}
		defer database.ClosePostgreSQL()
		logger.Info("PostgreSQL initialized successfully")
	} else {
		logger.Info("PostgreSQL is disabled, skipping initialization")
	}

	// 初始化 Redis
	if cfg.Redis.Enabled {
		if err := database.InitRedis(&cfg.Redis); err != nil {
			logger.Fatalf("Failed to init Redis: %v", err)
		}
		defer database.CloseRedis()
		logger.Info("Redis initialized successfully")
	} else {
		logger.Info("Redis is disabled, skipping initialization")
	}

	// 初始化 RabbitMQ
	if cfg.RabbitMQ.Enabled {
		if err := database.InitRabbitMQ(&cfg.RabbitMQ); err != nil {
			logger.Warnf("Failed to init RabbitMQ: %v", err)
			logger.Warn("RabbitMQ not available, some features may not work")
		} else {
			defer database.CloseRabbitMQ()
			logger.Info("RabbitMQ initialized successfully")
		}
	} else {
		logger.Info("RabbitMQ is disabled, skipping initialization")
	}

	logger.Info("Swagger UI: http://localhost:" + fmt.Sprintf("%d", cfg.Server.Port) + "/swagger/index.html")

	// 设置 Gin 运行模式
	gin.SetMode(cfg.Server.Mode)

	r := router.NewRouter()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Infof("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		logger.Fatalf("Server start failed: %v", err)
	}
}
