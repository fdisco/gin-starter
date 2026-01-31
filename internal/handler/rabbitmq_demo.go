package handler

import (
	"ginstarter/internal/database"
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
)

// RabbitMQSendRequest RabbitMQ 发送消息请求
type RabbitMQSendRequest struct {
	Queue   string `json:"queue" binding:"required" example:"demo_queue"`
	Message string `json:"message" binding:"required" example:"Hello RabbitMQ!"`
}

// RabbitMQExchangeRequest RabbitMQ 交换机发送请求
type RabbitMQExchangeRequest struct {
	Exchange   string `json:"exchange" binding:"required" example:"demo_exchange"`
	RoutingKey string `json:"routing_key" example:"demo.key"`
	Message    string `json:"message" binding:"required" example:"Hello Exchange!"`
}

// RabbitMQDemoSendHandler RabbitMQ 发送消息示例
//
// @Summary      RabbitMQ 发送消息到队列
// @Description  发送消息到指定队列（使用默认交换机）
// @Tags         RabbitMQ
// @Accept       json
// @Produce      json
// @Param        request  body      RabbitMQSendRequest  true  "消息参数"
// @Success      200      {object}  response.Response    "发送成功"
// @Failure      400      {object}  response.Response    "参数错误"
// @Failure      500      {object}  response.Response    "服务器错误"
// @Router       /demo/rabbitmq/send [post]
func RabbitMQDemoSendHandler(c *gin.Context) {
	if database.RabbitMQChannel == nil {
		response.ServerError(c, "RabbitMQ not available")
		return
	}

	var req RabbitMQSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 确保队列存在
	_, err := database.DeclareQueue(req.Queue)
	if err != nil {
		logger.Errorf("Declare queue failed: %v", err)
		response.ServerError(c, "队列声明失败")
		return
	}

	// 发送消息
	if err := database.SendToQueue(req.Queue, []byte(req.Message)); err != nil {
		logger.Errorf("Send message failed: %v", err)
		response.ServerError(c, "消息发送失败")
		return
	}

	response.SuccessWithMsg(c, "消息发送成功", gin.H{
		"queue":   req.Queue,
		"message": req.Message,
	})
}

// RabbitMQDemoExchangeHandler RabbitMQ 发送消息到交换机示例
//
// @Summary      RabbitMQ 发送消息到交换机
// @Description  发送消息到指定交换机
// @Tags         RabbitMQ
// @Accept       json
// @Produce      json
// @Param        request  body      RabbitMQExchangeRequest  true  "消息参数"
// @Success      200      {object}  response.Response        "发送成功"
// @Failure      400      {object}  response.Response        "参数错误"
// @Failure      500      {object}  response.Response        "服务器错误"
// @Router       /demo/rabbitmq/exchange [post]
func RabbitMQDemoExchangeHandler(c *gin.Context) {
	if database.RabbitMQChannel == nil {
		response.ServerError(c, "RabbitMQ not available")
		return
	}

	var req RabbitMQExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 确保交换机存在（direct 类型）
	if err := database.DeclareExchange(req.Exchange, "direct"); err != nil {
		logger.Errorf("Declare exchange failed: %v", err)
		response.ServerError(c, "交换机声明失败")
		return
	}

	// 发送消息
	if err := database.PublishMessage(req.Exchange, req.RoutingKey, []byte(req.Message)); err != nil {
		logger.Errorf("Publish message failed: %v", err)
		response.ServerError(c, "消息发布失败")
		return
	}

	response.SuccessWithMsg(c, "消息发布成功", gin.H{
		"exchange":    req.Exchange,
		"routing_key": req.RoutingKey,
		"message":     req.Message,
	})
}

// RabbitMQDemoConsumeHandler RabbitMQ 消费消息示例
//
// @Summary      RabbitMQ 开始消费消息
// @Description  开始消费指定队列的消息（非阻塞，后台运行）
// @Tags         RabbitMQ
// @Accept       json
// @Produce      json
// @Param        queue  query     string           true  "队列名"  example("demo_queue")
// @Success      200    {object}  response.Response  "开始消费"
// @Failure      400    {object}  response.Response  "参数错误"
// @Failure      500    {object}  response.Response  "服务器错误"
// @Router       /demo/rabbitmq/consume [post]
func RabbitMQDemoConsumeHandler(c *gin.Context) {
	if database.RabbitMQChannel == nil {
		response.ServerError(c, "RabbitMQ not available")
		return
	}

	queue := c.Query("queue")
	if queue == "" {
		response.BadRequest(c, "queue 不能为空")
		return
	}

	// 确保队列存在
	if _, err := database.DeclareQueue(queue); err != nil {
		logger.Errorf("Declare queue failed: %v", err)
		response.ServerError(c, "队列声明失败")
		return
	}

	// 开始消费
	msgCount := 0
	err := database.ConsumeMessage(queue, func(body []byte) error {
		msgCount++
		logger.Infof("Received message from [%s]: %s", queue, string(body))
		return nil
	})

	if err != nil {
		logger.Errorf("Consume failed: %v", err)
		response.ServerError(c, "消费启动失败")
		return
	}

	response.SuccessWithMsg(c, "消费已启动（后台运行）", gin.H{
		"queue": queue,
		"note":  "消息将输出到日志",
	})
}

// RabbitMQDemoStatsHandler RabbitMQ 状态检查
//
// @Summary      RabbitMQ 状态检查
// @Description  检查 RabbitMQ 连接状态
// @Tags         RabbitMQ
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response  "连接正常"
// @Failure      503  {object}  response.Response  "连接不可用"
// @Router       /demo/rabbitmq/stats [get]
func RabbitMQDemoStatsHandler(c *gin.Context) {
	if err := database.RabbitMQPing(); err != nil {
		response.ErrorWithCode(c, 503, "RabbitMQ 连接不可用")
		return
	}

	response.Success(c, gin.H{
		"status":    "connected",
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
	})
}
