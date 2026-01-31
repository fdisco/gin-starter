package logger

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger *zap.Logger
	sugarLogger  *zap.SugaredLogger
	once         sync.Once
)

// Init 初始化日志模块（线程安全，只可调用一次）
func Init(cfg *Config) error {
	var initErr error
	once.Do(func() {
		if cfg == nil {
			cfg = DefaultConfig()
		}

		level := parseLevel(cfg.Level)
		encoder := createEncoder(cfg.Format)
		writeSyncer := createWriteSyncer(cfg)

		core := zapcore.NewCore(encoder, writeSyncer, level)
		globalLogger = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
		sugarLogger = globalLogger.Sugar()
	})

	return initErr
}

// GetLogger 获取 zap.Logger 实例
func GetLogger() *zap.Logger {
	if globalLogger == nil {
		panic("logger not initialized, call Init() first")
	}
	return globalLogger
}

// GetSugar 获取 zap.SugaredLogger 实例
func GetSugar() *zap.SugaredLogger {
	if sugarLogger == nil {
		panic("logger not initialized, call Init() first")
	}
	return sugarLogger
}

// Sync 刷新缓冲区
func Sync() {
	if globalLogger != nil {
		_ = globalLogger.Sync()
	}
}

// parseLevel 解析日志级别
func parseLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// createEncoder 创建编码器
func createEncoder(format string) zapcore.Encoder {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	if format == "json" {
		return zapcore.NewJSONEncoder(encoderConfig)
	}
	return zapcore.NewConsoleEncoder(encoderConfig)
}

// createWriteSyncer 创建输出同步器
func createWriteSyncer(cfg *Config) zapcore.WriteSyncer {
	switch cfg.Output {
	case "file":
		return createFileWriter(cfg)
	case "both":
		return zapcore.NewMultiWriteSyncer(
			zapcore.AddSync(os.Stdout),
			createFileWriter(cfg),
		)
	default: // stdout
		return zapcore.AddSync(os.Stdout)
	}
}

// createFileWriter 创建文件写入器（支持切割）
func createFileWriter(cfg *Config) zapcore.WriteSyncer {
	// 确保目录存在
	dir := filepath.Dir(cfg.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic("failed to create log directory: " + err.Error())
	}

	return zapcore.AddSync(&lumberjack.Logger{
		Filename:   cfg.FilePath,
		MaxSize:    cfg.MaxSize,    // MB
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,     // days
		Compress:   cfg.Compress,
	})
}
