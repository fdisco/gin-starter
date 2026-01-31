package database

import (
	"context"
	"fmt"
	"ginstarter/config"
	"ginstarter/pkg/logger"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	// RedisClient 全局 Redis 连接实例
	RedisClient *redis.Client
	// RedisCtx 全局 Redis 上下文
	RedisCtx = context.Background()
)

// InitRedis 初始化 Redis 连接
func InitRedis(cfg *config.RedisConfig) error {
	if cfg == nil {
		return fmt.Errorf("redis config is nil")
	}

	RedisClient = redis.NewClient(&redis.Options{
		Addr:         cfg.Addr(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
	})

	// 测试连接
	if err := RedisClient.Ping(RedisCtx).Err(); err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}

	logger.Info("Redis connected successfully")
	return nil
}

// GetRedis 获取 Redis 客户端实例
func GetRedis() *redis.Client {
	if RedisClient == nil {
		panic("Redis not initialized, call InitRedis() first")
	}
	return RedisClient
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() error {
	if RedisClient == nil {
		return nil
	}
	return RedisClient.Close()
}

// RedisPing 测试 Redis 连接
func RedisPing() error {
	if RedisClient == nil {
		return fmt.Errorf("redis not initialized")
	}
	return RedisClient.Ping(RedisCtx).Err()
}

// ==================== 常用操作封装 ====================

// RedisSet 设置键值对（带过期时间）
func RedisSet(key string, value interface{}, expiration time.Duration) error {
	return GetRedis().Set(RedisCtx, key, value, expiration).Err()
}

// RedisGet 获取键值
func RedisGet(key string) (string, error) {
	return GetRedis().Get(RedisCtx, key).Result()
}

// RedisDel 删除键
func RedisDel(keys ...string) error {
	return GetRedis().Del(RedisCtx, keys...).Err()
}

// RedisExists 检查键是否存在
func RedisExists(keys ...string) (int64, error) {
	return GetRedis().Exists(RedisCtx, keys...).Result()
}

// RedisExpire 设置键过期时间
func RedisExpire(key string, expiration time.Duration) error {
	return GetRedis().Expire(RedisCtx, key, expiration).Err()
}

// RedisTTL 获取键剩余过期时间
func RedisTTL(key string) (time.Duration, error) {
	return GetRedis().TTL(RedisCtx, key).Result()
}

// ==================== Hash 操作 ====================

// RedisHSet 设置 Hash 字段
func RedisHSet(key string, field string, value interface{}) error {
	return GetRedis().HSet(RedisCtx, key, field, value).Err()
}

// RedisHGet 获取 Hash 字段
func RedisHGet(key string, field string) (string, error) {
	return GetRedis().HGet(RedisCtx, key, field).Result()
}

// RedisHGetAll 获取所有 Hash 字段
func RedisHGetAll(key string) (map[string]string, error) {
	return GetRedis().HGetAll(RedisCtx, key).Result()
}

// RedisHDel 删除 Hash 字段
func RedisHDel(key string, fields ...string) error {
	return GetRedis().HDel(RedisCtx, key, fields...).Err()
}

// ==================== List 操作 ====================

// RedisLPush 从左侧推入列表
func RedisLPush(key string, values ...interface{}) error {
	return GetRedis().LPush(RedisCtx, key, values...).Err()
}

// RedisRPush 从右侧推入列表
func RedisRPush(key string, values ...interface{}) error {
	return GetRedis().RPush(RedisCtx, key, values...).Err()
}

// RedisLPop 从左侧弹出
func RedisLPop(key string) (string, error) {
	return GetRedis().LPop(RedisCtx, key).Result()
}

// RedisRPop 从右侧弹出
func RedisRPop(key string) (string, error) {
	return GetRedis().RPop(RedisCtx, key).Result()
}

// RedisLRange 获取列表范围
func RedisLRange(key string, start, stop int64) ([]string, error) {
	return GetRedis().LRange(RedisCtx, key, start, stop).Result()
}

// ==================== Set 操作 ====================

// RedisSAdd 添加 Set 成员
func RedisSAdd(key string, members ...interface{}) error {
	return GetRedis().SAdd(RedisCtx, key, members...).Err()
}

// RedisSMembers 获取所有 Set 成员
func RedisSMembers(key string) ([]string, error) {
	return GetRedis().SMembers(RedisCtx, key).Result()
}

// RedisSIsMember 检查是否是 Set 成员
func RedisSIsMember(key string, member interface{}) (bool, error) {
	return GetRedis().SIsMember(RedisCtx, key, member).Result()
}

// RedisSRem 移除 Set 成员
func RedisSRem(key string, members ...interface{}) error {
	return GetRedis().SRem(RedisCtx, key, members...).Err()
}

// ==================== 分布式锁 ====================

// RedisLock 尝试获取分布式锁
func RedisLock(key string, value string, expiration time.Duration) (bool, error) {
	return GetRedis().SetNX(RedisCtx, key, value, expiration).Result()
}

// RedisUnlock 释放分布式锁（使用 Lua 脚本保证原子性）
func RedisUnlock(key string, value string) error {
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`
	return GetRedis().Eval(RedisCtx, script, []string{key}, value).Err()
}

// ==================== 统计信息 ====================

// RedisStats 获取 Redis 连接池统计信息
func RedisStats() *redis.PoolStats {
	if RedisClient == nil {
		return nil
	}
	return RedisClient.PoolStats()
}
