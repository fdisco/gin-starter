package handler

import (
	"ginstarter/internal/database"
	"ginstarter/pkg/logger"
	"ginstarter/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RedisSetRequest Redis 设置请求
type RedisSetRequest struct {
	Key   string `json:"key" binding:"required" example:"name"`
	Value string `json:"value" binding:"required" example:"John"`
	TTL   int    `json:"ttl" example:"60"` // 过期时间（秒），0 表示永不过期
}

// RedisDemoSetHandler Redis 设置示例
//
// @Summary      Redis 设置键值
// @Description  向 Redis 中设置键值对，支持设置过期时间
// @Tags         Redis
// @Accept       json
// @Produce      json
// @Param        request  body      RedisSetRequest  true  "设置参数"
// @Success      200      {object}  response.Response  "设置成功"
// @Failure      400      {object}  response.Response  "参数错误"
// @Failure      500      {object}  response.Response  "服务器错误"
// @Router       /demo/redis/set [post]
func RedisDemoSetHandler(c *gin.Context) {
	var req RedisSetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	var expiration time.Duration
	if req.TTL > 0 {
		expiration = time.Duration(req.TTL) * time.Second
	}

	if err := database.RedisSet(req.Key, req.Value, expiration); err != nil {
		logger.Errorf("Redis set failed: %v", err)
		response.ServerError(c, "Redis 操作失败")
		return
	}

	response.SuccessWithMsg(c, "设置成功", gin.H{
		"key":   req.Key,
		"value": req.Value,
		"ttl":   req.TTL,
	})
}

// RedisDemoGetHandler Redis 获取示例
//
// @Summary      Redis 获取键值
// @Description  从 Redis 中获取键值
// @Tags         Redis
// @Accept       json
// @Produce      json
// @Param        key  query     string  true  "键名"  example("name")
// @Success      200  {object}  response.Response  "获取成功"
// @Failure      404  {object}  response.Response  "键不存在"
// @Failure      500  {object}  response.Response  "服务器错误"
// @Router       /demo/redis/get [get]
func RedisDemoGetHandler(c *gin.Context) {
	key := c.Query("key")
	if key == "" {
		response.BadRequest(c, "key 不能为空")
		return
	}

	value, err := database.RedisGet(key)
	if err != nil {
		if err == redis.Nil {
			response.NotFound(c, "键不存在或已过期")
			return
		}
		logger.Errorf("Redis get failed: %v", err)
		response.ServerError(c, "Redis 操作失败")
		return
	}

	response.Success(c, gin.H{
		"key":   key,
		"value": value,
	})
}

// RedisDemoDelHandler Redis 删除示例
//
// @Summary      Redis 删除键
// @Description  从 Redis 中删除键
// @Tags         Redis
// @Accept       json
// @Produce      json
// @Param        key  query     string  true  "键名"  example("name")
// @Success      200  {object}  response.Response  "删除成功"
// @Failure      400  {object}  response.Response  "参数错误"
// @Failure      500  {object}  response.Response  "服务器错误"
// @Router       /demo/redis/del [delete]
func RedisDemoDelHandler(c *gin.Context) {
	key := c.Query("key")
	if key == "" {
		response.BadRequest(c, "key 不能为空")
		return
	}

	if err := database.RedisDel(key); err != nil {
		logger.Errorf("Redis del failed: %v", err)
		response.ServerError(c, "Redis 操作失败")
		return
	}

	response.SuccessWithMsg(c, "删除成功", gin.H{
		"key": key,
	})
}

// RedisDemoStatsHandler Redis 统计信息
//
// @Summary      Redis 统计信息
// @Description  获取 Redis 连接池统计信息
// @Tags         Redis
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response  "统计信息"
// @Router       /demo/redis/stats [get]
func RedisDemoStatsHandler(c *gin.Context) {
	stats := database.RedisStats()
	if stats == nil {
		response.Error(c, "Redis 未初始化")
		return
	}

	response.Success(c, gin.H{
		"hits":       stats.Hits,       // 命中次数
		"misses":     stats.Misses,     // 未命中次数
		"timeouts":   stats.Timeouts,   // 超时次数
		"total_conns": stats.TotalConns, // 总连接数
		"idle_conns": stats.IdleConns,  // 空闲连接数
		"stale_conns": stats.StaleConns, // 过期连接数
	})
}
