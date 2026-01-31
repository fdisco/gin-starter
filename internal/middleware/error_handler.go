package middleware

import (
	"fmt"
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler 统一错误处理中间件
// 处理业务错误并返回统一格式的响应
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// 根据错误类型返回不同的响应
			switch err.Type {
			case gin.ErrorTypeBind:
				// 参数绑定错误
				logger.Warnf("[BIND ERROR] %s: %v", c.Request.URL.Path, err.Err)
				response.BadRequest(c, "参数格式错误: "+err.Err.Error())

			case gin.ErrorTypeRender:
				// 渲染错误
				logger.Errorf("[RENDER ERROR] %s: %v", c.Request.URL.Path, err.Err)
				response.ServerError(c, "响应渲染失败")

			default:
				// 其他错误
				logger.Errorf("[ERROR] %s: %v", c.Request.URL.Path, err.Err)
				response.Error(c, err.Err.Error())
			}

			// 清除错误，防止 gin 默认处理
			c.Errors = c.Errors[:0]
		}
	}
}

// Error 快捷返回错误的方法
// 在 handler 中使用: middleware.Error(c, http.StatusBadRequest, "参数错误")
func Error(c *gin.Context, code int, message string) {
	c.Error(&gin.Error{
		Err:  fmt.Errorf(message),
		Type: gin.ErrorTypePublic,
	})
	c.Status(code)
}

// CustomError 自定义错误类型
type CustomError struct {
	Code    int
	Message string
}

func (e *CustomError) Error() string {
	return e.Message
}

// AbortWithError 中止请求并返回错误
func AbortWithError(c *gin.Context, code int, message string) {
	logger.Warnf("[ABORT] %s: %s", c.Request.URL.Path, message)

	switch code {
	case http.StatusBadRequest:
		response.BadRequest(c, message)
	case http.StatusUnauthorized:
		response.Unauthorized(c, message)
	case http.StatusForbidden:
		response.Forbidden(c, message)
	case http.StatusNotFound:
		response.NotFound(c, message)
	case http.StatusInternalServerError:
		response.ServerError(c, message)
	default:
		response.ErrorWithCode(c, code, message)
	}

	c.Abort()
}
