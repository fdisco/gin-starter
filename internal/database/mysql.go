package database

import (
	"fmt"
	"ginstarter/config"
	"ginstarter/pkg/logger"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	// DB 全局 MySQL 连接实例
	DB *gorm.DB
)

// InitMySQL 初始化 MySQL 连接
func InitMySQL(cfg *config.MySQLConfig) error {
	if cfg == nil {
		return fmt.Errorf("mysql config is nil")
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
	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect mysql: %w", err)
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
		return fmt.Errorf("failed to ping mysql: %w", err)
	}

	DB = db
	logger.Info("MySQL connected successfully")
	return nil
}

// GetDB 获取 MySQL 连接实例
func GetDB() *gorm.DB {
	if DB == nil {
		panic("MySQL not initialized, call InitMySQL() first")
	}
	return DB
}

// CloseMySQL 关闭 MySQL 连接
func CloseMySQL() error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

// Ping 测试 MySQL 连接
func Ping() error {
	if DB == nil {
		return fmt.Errorf("mysql not initialized")
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Ping()
}

// Stats 返回 MySQL 连接池统计信息
func Stats() (map[string]interface{}, error) {
	if DB == nil {
		return nil, fmt.Errorf("mysql not initialized")
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_conns":    stats.MaxOpenConnections,
		"open_conns":        stats.OpenConnections,
		"in_use":            stats.InUse,
		"idle":              stats.Idle,
		"wait_count":        stats.WaitCount,
		"wait_duration":     stats.WaitDuration,
		"max_idle_closed":   stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}, nil
}
