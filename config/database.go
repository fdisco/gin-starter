package config

import "fmt"

// MySQLConfig MySQL 数据库配置
type MySQLConfig struct {
	Enabled         bool   `mapstructure:"enabled"`           // 是否启用
	Host            string `mapstructure:"host"`              // 主机地址
	Port            int    `mapstructure:"port"`              // 端口
	Username        string `mapstructure:"username"`          // 用户名
	Password        string `mapstructure:"password"`          // 密码
	Database        string `mapstructure:"database"`          // 数据库名
	Charset         string `mapstructure:"charset"`           // 字符集
	MaxOpenConns    int    `mapstructure:"max_open_conns"`    // 最大连接数
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`    // 最大空闲连接数
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // 连接最大生命周期(秒)
	LogMode         bool   `mapstructure:"log_mode"`          // 是否开启 SQL 日志
}

// DSN 返回 MySQL 连接字符串
func (c *MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		c.Username, c.Password, c.Host, c.Port, c.Database, c.Charset)
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Enabled      bool   `mapstructure:"enabled"`        // 是否启用
	Host         string `mapstructure:"host"`           // 主机地址
	Port         int    `mapstructure:"port"`           // 端口
	Password     string `mapstructure:"password"`       // 密码
	DB           int    `mapstructure:"db"`             // 数据库索引
	PoolSize     int    `mapstructure:"pool_size"`      // 连接池大小
	MinIdleConns int    `mapstructure:"min_idle_conns"` // 最小空闲连接数
	MaxRetries   int    `mapstructure:"max_retries"`    // 最大重试次数
}

// Addr 返回 Redis 地址
func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// RabbitMQConfig RabbitMQ 配置
type RabbitMQConfig struct {
	Enabled        bool   `mapstructure:"enabled"`         // 是否启用
	Host           string `mapstructure:"host"`            // 主机地址
	Port           int    `mapstructure:"port"`            // 端口
	Username       string `mapstructure:"username"`        // 用户名
	Password       string `mapstructure:"password"`        // 密码
	Vhost          string `mapstructure:"vhost"`           // 虚拟主机
	Heartbeat      int    `mapstructure:"heartbeat"`       // 心跳间隔(秒)
	ReconnectDelay int    `mapstructure:"reconnect_delay"` // 重连延迟(秒)
}

// PostgreSQLConfig PostgreSQL 数据库配置
type PostgreSQLConfig struct {
	Enabled         bool   `mapstructure:"enabled"`           // 是否启用
	Host            string `mapstructure:"host"`              // 主机地址
	Port            int    `mapstructure:"port"`              // 端口
	Username        string `mapstructure:"username"`          // 用户名
	Password        string `mapstructure:"password"`          // 密码
	Database        string `mapstructure:"database"`          // 数据库名
	SSLMode         string `mapstructure:"ssl_mode"`          // SSL模式: disable/require/verify-ca/verify-full
	MaxOpenConns    int    `mapstructure:"max_open_conns"`    // 最大连接数
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`    // 最大空闲连接数
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // 连接最大生命周期(秒)
	LogMode         bool   `mapstructure:"log_mode"`          // 是否开启 SQL 日志
}

// DSN 返回 PostgreSQL 连接字符串
func (c *PostgreSQLConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.Username, c.Password, c.Database, c.SSLMode)
}

// URL 返回 RabbitMQ 连接 URL
func (c *RabbitMQConfig) URL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d%s",
		c.Username, c.Password, c.Host, c.Port, c.Vhost)
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret       string `mapstructure:"secret"`        // 密钥
	ExpireHours  int    `mapstructure:"expire_hours"`  // Access Token 过期时间
	RefreshHours int    `mapstructure:"refresh_hours"` // Refresh Token 过期时间
	Issuer       string `mapstructure:"issuer"`        // 签发者
}
