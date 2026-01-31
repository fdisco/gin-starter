package database

import (
	"context"
	"fmt"
	"ginstarter/config"
	"ginstarter/pkg/logger"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

var (
	// RabbitMQConn 全局 RabbitMQ 连接
	RabbitMQConn *amqp091.Connection
	// RabbitMQChannel 全局 RabbitMQ 通道
	RabbitMQChannel *amqp091.Channel
	// rabbitMQOnce 确保只初始化一次
	rabbitMQOnce sync.Once
)

// InitRabbitMQ 初始化 RabbitMQ 连接
func InitRabbitMQ(cfg *config.RabbitMQConfig) error {
	var initErr error

	rabbitMQOnce.Do(func() {
		if cfg == nil {
			initErr = fmt.Errorf("rabbitmq config is nil")
			return
		}

		conn, err := amqp091.Dial(cfg.URL())
		if err != nil {
			initErr = fmt.Errorf("failed to connect rabbitmq: %w", err)
			return
		}

		ch, err := conn.Channel()
		if err != nil {
			conn.Close()
			initErr = fmt.Errorf("failed to open channel: %w", err)
			return
		}

		RabbitMQConn = conn
		RabbitMQChannel = ch

		logger.Info("RabbitMQ connected successfully")
	})

	return initErr
}

// GetRabbitMQChannel 获取 RabbitMQ 通道
func GetRabbitMQChannel() *amqp091.Channel {
	if RabbitMQChannel == nil {
		panic("RabbitMQ not initialized, call InitRabbitMQ() first")
	}
	return RabbitMQChannel
}

// CloseRabbitMQ 关闭 RabbitMQ 连接
func CloseRabbitMQ() {
	if RabbitMQChannel != nil {
		RabbitMQChannel.Close()
	}
	if RabbitMQConn != nil {
		RabbitMQConn.Close()
	}
}

// RabbitMQPing 测试 RabbitMQ 连接
func RabbitMQPing() error {
	if RabbitMQConn == nil {
		return fmt.Errorf("rabbitmq not initialized")
	}
	return nil
}

// ==================== Exchange 操作 ====================

// DeclareExchange 声明交换机
func DeclareExchange(name, kind string) error {
	return GetRabbitMQChannel().ExchangeDeclare(
		name,  // 交换机名称
		kind,  // 类型: direct, topic, fanout, headers
		true,  // 持久化
		false, // 自动删除
		false, // 内部使用
		false, // 等待服务器确认
		nil,   // 额外参数
	)
}

// DeclareQueue 声明队列
func DeclareQueue(name string) (amqp091.Queue, error) {
	return GetRabbitMQChannel().QueueDeclare(
		name,  // 队列名称
		true,  // 持久化
		false, // 自动删除
		false, // 排他性
		false, // 等待服务器确认
		nil,   // 额外参数
	)
}

// BindQueue 绑定队列到交换机
func BindQueue(queue, exchange, routingKey string) error {
	return GetRabbitMQChannel().QueueBind(
		queue,
		routingKey,
		exchange,
		false,
		nil,
	)
}

// ==================== 生产者 ====================

// PublishMessage 发布消息到交换机
func PublishMessage(exchange, routingKey string, body []byte) error {
	return GetRabbitMQChannel().Publish(
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent, // 消息持久化
			Timestamp:    time.Now(),
		},
	)
}

// SendToQueue 发送消息到队列（使用默认交换机）
func SendToQueue(queue string, body []byte) error {
	return GetRabbitMQChannel().Publish(
		"",    // 默认交换机
		queue, // 队列名称作为 routing key
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
			Timestamp:    time.Now(),
		},
	)
}

// ==================== 消费者 ====================

// ConsumeMessage 消费消息
func ConsumeMessage(queue string, handler func([]byte) error) error {
	msgs, err := GetRabbitMQChannel().Consume(
		queue,
		"",    // 消费者标签
		false, // auto-ack（手动确认）
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				logger.Errorf("Message handler error: %v", err)
				msg.Nack(false, true) // 否定确认，重新入队
			} else {
				msg.Ack(false) // 确认消息
			}
		}
	}()

	return nil
}

// ConsumeWithContext 带上下文的消费
func ConsumeWithContext(ctx context.Context, queue string, handler func([]byte) error) error {
	msgs, err := GetRabbitMQChannel().Consume(
		queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				logger.Info("Consumer stopped by context")
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				if err := handler(msg.Body); err != nil {
					logger.Errorf("Message handler error: %v", err)
					msg.Nack(false, true)
				} else {
					msg.Ack(false)
				}
			}
		}
	}()

	return nil
}

// ==================== RPC 模式 ====================

// RPCClient RPC 客户端
func RPCClient(exchange, routingKey string, body []byte, timeout time.Duration) ([]byte, error) {
	ch := GetRabbitMQChannel()

	// 创建临时回调队列
	q, err := ch.QueueDeclare(
		"",    // 自动生成队列名
		false, // 非持久化
		true,  // 自动删除
		true,  // 排他性
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}
	defer ch.QueueDelete(q.Name, false, false, false)

	// 设置消费
	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	// 发送请求
	corrID := generateCorrelationID()
	err = ch.Publish(
		exchange,
		routingKey,
		false,
		false,
		amqp091.Publishing{
			ContentType:   "application/json",
			CorrelationId: corrID,
			ReplyTo:       q.Name,
			Body:          body,
		},
	)
	if err != nil {
		return nil, err
	}

	// 等待响应
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("rpc timeout")
		case msg := <-msgs:
			if msg.CorrelationId == corrID {
				return msg.Body, nil
			}
		}
	}
}

// generateCorrelationID 生成简单的关联ID
func generateCorrelationID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
