package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

// GlobalConfig 全局配置实例
var GlobalConfig *Config

// ServerConfig 服务配置
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

// Config 总配置
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Log        LogConfig        `mapstructure:"log"`
	MySQL      MySQLConfig      `mapstructure:"mysql"`
	Redis      RedisConfig      `mapstructure:"redis"`
	RabbitMQ   RabbitMQConfig   `mapstructure:"rabbitmq"`
	PostgreSQL PostgreSQLConfig `mapstructure:"postgresql"`
	JWT        JWTConfig        `mapstructure:"jwt"`
}

// Load 加载配置文件
// env: dev 或 prod
func Load(env string) (*Config, error) {
	if env == "" {
		env = "dev"
	}

	v := viper.New()

	// 设置配置文件名
	configName := env
	v.SetConfigName(configName)

	// 设置配置文件类型
	v.SetConfigType("yaml")

	// 添加配置文件搜索路径
	v.AddConfigPath("./config")      // 当前目录下的 config
	v.AddConfigPath("../config")     // 上级目录
	v.AddConfigPath(getConfigPath()) // 基于当前文件的路径

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 替换环境变量（格式：${VAR} 或 $VAR）
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 解析到结构体
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	GlobalConfig = &cfg
	return &cfg, nil
}

// MustLoad 加载配置，失败则 panic
func MustLoad(env string) *Config {
	cfg, err := Load(env)
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}
	return cfg
}

// GetConfig 获取全局配置（需先调用 Load 或 MustLoad）
func GetConfig() *Config {
	if GlobalConfig == nil {
		panic("config not loaded, call Load() first")
	}
	return GlobalConfig
}

// IsDev 是否为开发环境
func IsDev() bool {
	return GetConfig().Server.Mode == "debug"
}

// IsProd 是否为生产环境
func IsProd() bool {
	return GetConfig().Server.Mode == "release"
}

// getConfigPath 获取配置文件所在目录（用于在任意目录运行）
func getConfigPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Dir(filename)
}
