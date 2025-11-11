package config

import (
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	Environment string         `mapstructure:"ENVIRONMENT"`
	Server      ServerConfig   `mapstructure:"SERVER"`
	MySQL       MySQLConfig    `mapstructure:"MYSQL"`
	JWT         JWTConfig      `mapstructure:"JWT"`
	CORS        CORSConfig     `mapstructure:"CORS"`
	Auth        AuthConfig     `mapstructure:"AUTH"`
	BCrypt      BCryptConfig   `mapstructure:"BCRYPT"`
	Cookie      CookieConfig   `mapstructure:"COOKIE"`
	Provider    ProviderConfig `mapstructure:"PROVIDER"`
}

type ServerConfig struct {
	Port int `mapstructure:"PORT"`
}

type MySQLConfig struct {
	DSN string `mapstructure:"DSN"`
}

type JWTConfig struct {
	Alg              string `mapstructure:"ALG"`
	AccessTTL        string `mapstructure:"ACCESS_TTL"`
	RefreshTTL       string `mapstructure:"REFRESH_TTL"`
	StreamTTL        string `mapstructure:"STREAM_TTL"`
	PrivateKey       string `mapstructure:"PRIVATE_KEY"`
	PublicKey        string `mapstructure:"PUBLIC_KEY"`
	RefreshPrivateKey string `mapstructure:"REFRESH_PRIVATE_KEY"`
	RefreshPublicKey  string `mapstructure:"REFRESH_PUBLIC_KEY"`
}

type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"ALLOWED_ORIGINS"`
}

type AuthConfig struct {
	AllowSelfRegister bool `mapstructure:"ALLOW_SELF_REGISTER"`
}

type BCryptConfig struct {
	Cost int `mapstructure:"COST"`
}

type CookieConfig struct {
	Secure   bool   `mapstructure:"SECURE"`
	SameSite string `mapstructure:"SAMESITE"`
}

type ProviderConfig struct {
	RequestTimeoutMs int `mapstructure:"REQUEST_TIMEOUT_MS"`
	MaxRetries       int `mapstructure:"MAX_RETRIES"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		// 如果配置文件不存在，使用默认值
		viper.Reset()
	}

	cfg := &Config{
		Environment: viper.GetString("ENVIRONMENT"),
		Server: ServerConfig{
			Port: viper.GetInt("PORT"),
		},
		MySQL: MySQLConfig{
			DSN: viper.GetString("MYSQL_DSN"),
		},
		JWT: JWTConfig{
			Alg:              viper.GetString("JWT_ALG"),
			AccessTTL:        viper.GetString("JWT_ACCESS_TTL"),
			RefreshTTL:       viper.GetString("JWT_REFRESH_TTL"),
			StreamTTL:        viper.GetString("JWT_STREAM_TTL"),
			PrivateKey:       viper.GetString("JWT_PRIVATE_KEY"),
			PublicKey:        viper.GetString("JWT_PUBLIC_KEY"),
			RefreshPrivateKey: viper.GetString("JWT_REFRESH_PRIVATE_KEY"),
			RefreshPublicKey:  viper.GetString("JWT_REFRESH_PUBLIC_KEY"),
		},
		CORS: CORSConfig{
			AllowedOrigins: viper.GetStringSlice("CORS_ALLOWED_ORIGINS"),
		},
		Auth: AuthConfig{
			AllowSelfRegister: viper.GetBool("AUTH_ALLOW_SELF_REGISTER"),
		},
		BCrypt: BCryptConfig{
			Cost: viper.GetInt("BCRYPT_COST"),
		},
		Cookie: CookieConfig{
			Secure:   viper.GetBool("COOKIE_SECURE"),
			SameSite: viper.GetString("COOKIE_SAMESITE"),
		},
		Provider: ProviderConfig{
			RequestTimeoutMs: viper.GetInt("PROVIDER_REQUEST_TIMEOUT_MS"),
			MaxRetries:       viper.GetInt("PROVIDER_MAX_RETRIES"),
		},
	}

	return cfg, nil
}
