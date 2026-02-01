package handler

import (
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"

	"github.com/gin-gonic/gin"
)

// PingResponse 健康检查响应
type PingResponse struct {
	Status    string `json:"status" example:"ok"`
	Timestamp string `json:"timestamp" example:"2026-01-31 21:28:34"`
	Version   string `json:"version" example:"v1.0.1"`
}

// PingHandler 处理健康检查请求
//
// @Summary      健康检查
// @Description  服务器健康检查接口，返回服务当前状态、时间戳和版本信息
// @Tags         基础
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response{data=PingResponse}  "服务正常运行"
// @Failure      500  {object}  response.Response                    "服务器内部错误"
// @Router       /ping [get]
func PingHandler(c *gin.Context) {
	logger.Debugf("Ping request from %s", c.ClientIP())

	resp := PingResponse{
		Status:    "ok",
		Timestamp: c.GetString("now"),
		Version:   "v1.0.1",
	}

	response.Success(c, resp)
}

// HelloResponse 欢迎信息响应
type HelloResponse struct {
	Message string `json:"message" example:"Hello, Gopher!"`
	Env     string `json:"env" example:"dev"`
}

// HelloHandler 返回欢迎信息
//
// @Summary      欢迎信息
// @Description  返回欢迎信息，支持通过 name 参数自定义称呼
// @Tags         基础
// @Accept       json
// @Produce      json
// @Param        name  query     string  false  "用户名称"  default(World)  example(Gopher)
// @Success      200   {object}  response.Response{data=HelloResponse}  "成功响应"
// @Failure      500   {object}  response.Response                    "服务器内部错误"
// @Router       /hello [get]
func HelloHandler(c *gin.Context) {
	name := c.DefaultQuery("name", "World")

	logger.WithFields(map[string]interface{}{
		"client_ip": c.ClientIP(),
		"name":      name,
	}).Info("Hello request received")

	response.SuccessWithMsg(c, "欢迎访问", gin.H{
		"message": "Hello, " + name + "!",
		"env":     c.GetString("env"),
	})
}
