package database

import (
	"context"
	"ginstarter/pkg/logger"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

// GormLogger GORM 日志适配器
type GormLogger struct {
	SlowThreshold         time.Duration
	SourceField           string
	SkipErrRecordNotFound bool
}

// NewGormLogger 创建 GORM 日志适配器
func NewGormLogger() *GormLogger {
	return &GormLogger{
		SlowThreshold:         200 * time.Millisecond, // 慢查询阈值
		SkipErrRecordNotFound: true,
	}
}

// LogMode 实现 gormlogger.Interface 接口
func (l *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return l
}

// Info 实现 gormlogger.Interface 接口
func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	logger.Infof(msg, data...)
}

// Warn 实现 gormlogger.Interface 接口
func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	logger.Warnf(msg, data...)
}

// Error 实现 gormlogger.Interface 接口
func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	logger.Errorf(msg, data...)
}

// Trace 实现 gormlogger.Interface 接口 - 记录 SQL
func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := map[string]interface{}{
		"elapsed": elapsed.String(),
		"rows":    rows,
		"sql":     sql,
	}

	// 慢查询警告
	if elapsed > l.SlowThreshold {
		logger.WithFields(fields).Warnf("[SLOW SQL] %s", sql)
		return
	}

	// 错误日志（忽略 RecordNotFound）
	if err != nil && !l.SkipErrRecordNotFound {
		logger.WithFields(fields).Errorf("[SQL ERROR] %v | %s", err, sql)
		return
	}

	// 正常日志
	logger.WithFields(fields).Debug("[SQL]")
}
