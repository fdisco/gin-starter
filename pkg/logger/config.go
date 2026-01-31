package logger

// Config 日志配置
type Config struct {
	Level      string `yaml:"level" json:"level"`           // 日志级别: debug, info, warn, error
	Format     string `yaml:"format" json:"format"`         // 输出格式: json, console
	Output     string `yaml:"output" json:"output"`         // 输出位置: stdout, file, both
	FilePath   string `yaml:"file_path" json:"file_path"`   // 日志文件路径
	MaxSize    int    `yaml:"max_size" json:"max_size"`     // 单个文件最大大小(MB)
	MaxBackups int    `yaml:"max_backups" json:"max_backups"` // 最大备份数
	MaxAge     int    `yaml:"max_age" json:"max_age"`       // 最大保存天数
	Compress   bool   `yaml:"compress" json:"compress"`     // 是否压缩
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Level:      "info",
		Format:     "console",
		Output:     "stdout",
		FilePath:   "./storage/logs/app.log",
		MaxSize:    100,  // 100MB
		MaxBackups: 10,
		MaxAge:     30,   // 30天
		Compress:   true,
	}
}
