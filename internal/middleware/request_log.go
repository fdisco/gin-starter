package middleware

import (
	"ginstarter/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLog 请求日志中间件
// 记录每个请求的详细信息
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		method := c.Request.Method
		clientIP := c.ClientIP()

		// 处理请求
		c.Next()

		// 计算耗时
		latency := time.Since(start)
		statusCode := c.Writer.Status()

		// 组装请求信息
		if raw != "" {
			path = path + "?" + raw
		}

		// 根据状态码选择日志级别
		fields := map[string]interface{}{
			"status":     statusCode,
			"latency":    latency.String(),
			"client_ip":  clientIP,
			"method":     method,
			"path":       path,
			"errors":     c.Errors.String(),
		}

		switch {
		case statusCode >= 500:
			logger.WithFields(fields).Error("[REQUEST]")
		case statusCode >= 400:
			logger.WithFields(fields).Warn("[REQUEST]")
		default:
			logger.WithFields(fields).Debug("[REQUEST]")
		}
	}
}

// RequestLogWithSkipPaths 带跳过路径的请求日志中间件
func RequestLogWithSkipPaths(skipPaths []string) gin.HandlerFunc {
	skipMap := make(map[string]bool)
	for _, path := range skipPaths {
		skipMap[path] = true
	}

	return func(c *gin.Context) {
		if skipMap[c.Request.URL.Path] {
			c.Next()
			return
		}

		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		method := c.Request.Method
		clientIP := c.ClientIP()

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		fields := map[string]interface{}{
			"status":    statusCode,
			"latency":   latency.String(),
			"client_ip": clientIP,
			"method":    method,
			"path":      path,
		}

		logger.WithFields(fields).Info("[REQUEST]")
	}
}
