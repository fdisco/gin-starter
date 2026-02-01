package database

import (
	"fmt"
	"ginstarter/config"
	"ginstarter/pkg/logger"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	// PostgresDB 全局 PostgreSQL 连接实例
	PostgresDB *gorm.DB
)

// InitPostgreSQL 初始化 PostgreSQL 连接
func InitPostgreSQL(cfg *config.PostgreSQLConfig) error {
	if cfg == nil {
		return fmt.Errorf("postgresql config is nil")
	}

	dsn := cfg.DSN()

	// GORM 配置
	gormConfig := &gorm.Config{
		// 命名策略
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 使用单数表名
		},
		// 是否禁用默认事务
		SkipDefaultTransaction: false,
	}

	// SQL 日志配置
	if cfg.LogMode {
		gormConfig.Logger = NewGormLogger()
	}

	// 连接数据库
	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect postgresql: %w", err)
	}

	// 获取底层 SQL DB
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql db: %w", err)
	}

	// 设置连接池
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping postgresql: %w", err)
	}

	PostgresDB = db
	logger.Info("PostgreSQL connected successfully")
	return nil
}

// GetPostgresDB 获取 PostgreSQL 连接实例
func GetPostgresDB() *gorm.DB {
	if PostgresDB == nil {
		panic("PostgreSQL not initialized, call InitPostgreSQL() first")
	}
	return PostgresDB
}

// ClosePostgreSQL 关闭 PostgreSQL 连接
func ClosePostgreSQL() error {
	if PostgresDB == nil {
		return nil
	}

	sqlDB, err := PostgresDB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

// PingPostgres 测试 PostgreSQL 连接
func PingPostgres() error {
	if PostgresDB == nil {
		return fmt.Errorf("postgresql not initialized")
	}

	sqlDB, err := PostgresDB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Ping()
}

// PostgresStats 返回 PostgreSQL 连接池统计信息
func PostgresStats() (map[string]interface{}, error) {
	if PostgresDB == nil {
		return nil, fmt.Errorf("postgresql not initialized")
	}

	sqlDB, err := PostgresDB.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_conns":      stats.MaxOpenConnections,
		"open_conns":          stats.OpenConnections,
		"in_use":              stats.InUse,
		"idle":                stats.Idle,
		"wait_count":          stats.WaitCount,
		"wait_duration":       stats.WaitDuration,
		"max_idle_closed":     stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}, nil
}
