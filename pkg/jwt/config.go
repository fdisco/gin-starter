package jwt

// Config JWT 配置
type Config struct {
	Secret          string `mapstructure:"secret"`           // 密钥
	ExpireHours     int    `mapstructure:"expire_hours"`     // 过期时间（小时）
	RefreshHours    int    `mapstructure:"refresh_hours"`    // 刷新令牌过期时间（小时）
	Issuer          string `mapstructure:"issuer"`           // 签发者
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Secret:       "your-secret-key-change-in-production",
		ExpireHours:  24,   // 1天
		RefreshHours: 168,  // 7天
		Issuer:       "gin-template",
	}
}
