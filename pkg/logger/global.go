package logger

import "go.uber.org/zap"

// 提供全局快捷访问方法，方便使用：logger.Info("msg")

// Debug 输出 debug 级别日志
func Debug(args ...interface{}) {
	GetSugar().Debug(args...)
}

// Debugf 输出格式化的 debug 级别日志
func Debugf(format string, args ...interface{}) {
	GetSugar().Debugf(format, args...)
}

// Info 输出 info 级别日志
func Info(args ...interface{}) {
	GetSugar().Info(args...)
}

// Infof 输出格式化的 info 级别日志
func Infof(format string, args ...interface{}) {
	GetSugar().Infof(format, args...)
}

// Warn 输出 warn 级别日志
func Warn(args ...interface{}) {
	GetSugar().Warn(args...)
}

// Warnf 输出格式化的 warn 级别日志
func Warnf(format string, args ...interface{}) {
	GetSugar().Warnf(format, args...)
}

// Error 输出 error 级别日志
func Error(args ...interface{}) {
	GetSugar().Error(args...)
}

// Errorf 输出格式化的 error 级别日志
func Errorf(format string, args ...interface{}) {
	GetSugar().Errorf(format, args...)
}

// Fatal 输出 fatal 级别日志并退出程序
func Fatal(args ...interface{}) {
	GetSugar().Fatal(args...)
}

// Fatalf 输出格式化的 fatal 级别日志并退出程序
func Fatalf(format string, args ...interface{}) {
	GetSugar().Fatalf(format, args...)
}

// WithField 添加字段到日志
func WithField(key string, value interface{}) *zap.SugaredLogger {
	return GetSugar().With(key, value)
}

// WithFields 添加多个字段到日志
func WithFields(fields map[string]interface{}) *zap.SugaredLogger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return GetSugar().With(args...)
}

// Named 创建带名称的 logger
func Named(name string) *zap.SugaredLogger {
	return GetSugar().Named(name)
}
