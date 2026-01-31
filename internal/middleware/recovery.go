package middleware

import (
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recovery 全局错误恢复中间件
// 捕获 panic 并返回统一的错误响应
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录错误堆栈
				logger.Errorf("[PANIC] %v\n%s", err, string(debug.Stack()))

				// 返回统一的错误响应
				response.ServerError(c, "服务器内部错误")

				// 终止后续处理
				c.Abort()
			}
		}()

		c.Next()
	}
}

// RecoveryWithHandler 自定义错误处理逻辑的 Recovery 中间件
func RecoveryWithHandler(handle func(c *gin.Context, err interface{})) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Errorf("[PANIC] %v\n%s", err, string(debug.Stack()))
				handle(c, err)
				c.Abort()
			}
		}()

		c.Next()
	}
}
