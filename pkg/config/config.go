package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	AWS      AWSConfig
	Cache    CacheConfig
}

type AppConfig struct {
	Port         string `mapstructure:"APP_PORT"`
	Env          string `mapstructure:"APP_ENV"`
	OriginDomain string `mapstructure:"APP_ORIGIN_DOMAIN"`
	JWTSecret    string `mapstructure:"APP_JWT_SECRET"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"DATABASE_MYSQL_HOST"`
	Port     string `mapstructure:"DATABASE_MYSQL_PORT"`
	Username string `mapstructure:"DATABASE_MYSQL_USERNAME"`
	Password string `mapstructure:"DATABASE_MYSQL_PASSWORD"`
	Name     string `mapstructure:"DATABASE_MYSQL_NAME"`
}

type AWSConfig struct {
	S3Bucket           string `mapstructure:"AWS_S3BUCKET"`
	CDN                string `mapstructure:"AWS_CDN"`
	LocalstackEndpoint string `mapstructure:"AWS_LOCALSTACK_ENDPOINT"` // set only on local env
}

type CacheConfig struct {
	Addr     string `mapstructure:"REDIS_ADDR"`
	Password string `mapstructure:"REDIS_PASSWORD"`
	DB       int    `mapstructure:"REDIS_DB"`
}

func Load() (*Config, error) {
	viper.AutomaticEnv()
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("DATABASE_MYSQL_PORT", "3306")

	cfg := &Config{
		App: AppConfig{
			Port:         viper.GetString("APP_PORT"),
			Env:          viper.GetString("APP_ENV"),
			OriginDomain: viper.GetString("APP_ORIGIN_DOMAIN"),
			JWTSecret:    viper.GetString("APP_JWT_SECRET"),
		},
		Database: DatabaseConfig{
			Host:     viper.GetString("DATABASE_MYSQL_HOST"),
			Port:     viper.GetString("DATABASE_MYSQL_PORT"),
			Username: viper.GetString("DATABASE_MYSQL_USERNAME"),
			Password: viper.GetString("DATABASE_MYSQL_PASSWORD"),
			Name:     viper.GetString("DATABASE_MYSQL_NAME"),
		},
		AWS: AWSConfig{
			S3Bucket:           viper.GetString("AWS_S3BUCKET"),
			CDN:                viper.GetString("AWS_CDN"),
			LocalstackEndpoint: viper.GetString("AWS_LOCALSTACK_ENDPOINT"),
		},
		Cache: CacheConfig{
			Addr:     viper.GetString("REDIS_ADDR"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// validate fails fast on settings the service cannot run safely without.
// An empty JWT secret in particular would make every HMAC token forgeable.
func (c *Config) validate() error {
	required := map[string]string{
		"APP_JWT_SECRET":          c.App.JWTSecret,
		"DATABASE_MYSQL_HOST":     c.Database.Host,
		"DATABASE_MYSQL_USERNAME": c.Database.Username,
		"DATABASE_MYSQL_NAME":     c.Database.Name,
		"AWS_S3BUCKET":            c.AWS.S3Bucket,
	}
	var missing []string
	for name, value := range required {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}
