package handler

import (
	"ginstarter/internal/middleware"
	"ginstarter/pkg/response"

	"github.com/gin-gonic/gin"
)

// PanicDemoHandler 触发 panic 的测试接口
//
// @Summary      Panic 测试（nil map）
// @Description  触发 nil map assignment panic，测试全局恢复中间件是否能正确处理
// @Tags         测试
// @Accept       json
// @Produce      json
// @Success      500  {object}  response.Response  "服务器内部错误（panic 被恢复）"
// @Router       /test/panic [get]
func PanicDemoHandler(c *gin.Context) {
	var a map[string]string
	a["key"] = "value"

	response.Success(c, "不会执行到这里")
}

// PanicWithMsgDemoHandler 带消息的 panic
//
// @Summary      Panic 测试（自定义消息）
// @Description  触发带有自定义消息的 panic，测试 panic 信息捕获
// @Tags         测试
// @Accept       json
// @Produce      json
// @Success      500  {object}  response.Response  "服务器内部错误"
// @Router       /test/panic-msg [get]
func PanicWithMsgDemoHandler(c *gin.Context) {
	panic("主动抛出的 panic 错误")
}

// ErrorAbortDemoHandler 使用 AbortWithError 的错误处理示例
//
// @Summary      Abort 错误示例
// @Description  演示使用 AbortWithError 中止请求并返回 403 错误
// @Tags         测试
// @Accept       json
// @Produce      json
// @Success      403  {object}  response.Response  "权限不足"
// @Router       /test/abort [get]
func ErrorAbortDemoHandler(c *gin.Context) {
	middleware.AbortWithError(c, 403, "您没有权限访问此资源")
}
