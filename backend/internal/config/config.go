package config

import (
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	CSRF     CSRFConfig     `yaml:"csrf"`
	AES      AESConfig      `yaml:"aes"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	DSN         string `yaml:"dsn"`
	MaxOpen     int    `yaml:"max_open"`
	MaxIdle     int    `yaml:"max_idle"`
	MaxLifetime int    `yaml:"max_lifetime"`
}

type JWTConfig struct {
	AccessSecret  string `yaml:"-"`
	RefreshSecret string `yaml:"-"`
	AccessExpiry  int    `yaml:"access_expiry"`
	RefreshExpiry int    `yaml:"refresh_expiry"`
}

type CSRFConfig struct {
	Secret   string `yaml:"-"`
	SameSite int    `yaml:"same_site"`
}

type AESConfig struct {
	EncryptionKey string `yaml:"-"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: "8080",
			Mode: "debug",
		},
		Database: DatabaseConfig{
			DSN:         "host=localhost user=postgres password=postgres dbname=simv port=5432 sslmode=disable",
			MaxOpen:     25,
			MaxIdle:     10,
			MaxLifetime: 300,
		},
		JWT: JWTConfig{
			AccessExpiry:  15,
			RefreshExpiry: 10080,
		},
		CSRF: CSRFConfig{
			SameSite: 2,
		},
	}

	data, err := os.ReadFile("config/config.yaml")
	if err == nil {
		yaml.Unmarshal(data, cfg)
	}

	if v := os.Getenv("SERVER_PORT"); v != "" {
		cfg.Server.Port = v
	}
	if v := os.Getenv("GIN_MODE"); v != "" {
		cfg.Server.Mode = v
	}
	if v := os.Getenv("DB_DSN"); v != "" {
		cfg.Database.DSN = v
	}
	if v := os.Getenv("DB_MAX_OPEN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Database.MaxOpen = n
		}
	}
	if v := os.Getenv("JWT_ACCESS_SECRET"); v != "" {
		cfg.JWT.AccessSecret = v
	}
	if v := os.Getenv("JWT_REFRESH_SECRET"); v != "" {
		cfg.JWT.RefreshSecret = v
	}
	if v := os.Getenv("JWT_ACCESS_EXPIRY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.JWT.AccessExpiry = n
		}
	}
	if v := os.Getenv("JWT_REFRESH_EXPIRY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.JWT.RefreshExpiry = n
		}
	}
	if v := os.Getenv("AES_ENCRYPTION_KEY"); v != "" {
		cfg.AES.EncryptionKey = v
	}
	if v := os.Getenv("CSRF_SECRET"); v != "" {
		cfg.CSRF.Secret = v
	}

	return cfg, nil
}
