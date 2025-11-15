package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logstash LogstashConfig
	Zalo     ZaloConfig
}

type ServerConfig struct {
	Port      int
	Host      string
	SecretKey string
}

type DatabaseConfig struct {
	Path string
}

type LogstashConfig struct {
	Enabled  bool
	Host     string
	Port     int
	Protocol string
}

type ZaloConfig struct {
	Enabled     bool
	BotToken    string
	VerifyToken string
	WebhookURL  string
	RecipientID []string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}
	cfg := &Config{
		Server: ServerConfig{
			Port:      getEnvAsInt("SERVER_PORT", 8080),
			Host:      getEnv("SERVER_HOST", "0.0.0.0"),
			SecretKey: getEnv("SECRET_KEY", ""),
		},
		Database: DatabaseConfig{
			Path: getEnv("DATABASE_PATH", "./data/webhook.db"),
		},
		Logstash: LogstashConfig{
			Enabled:  getEnvAsBool("LOGSTASH_ENABLED", true),
			Host:     getEnv("LOGSTASH_HOST", "localhost"),
			Port:     getEnvAsInt("LOGSTASH_PORT", 5044),
			Protocol: getEnv("LOGSTASH_PROTOCOL", "tcp"),
		},
		Zalo: ZaloConfig{
			Enabled:     getEnvAsBool("ZALO_ENABLED", true),
			BotToken:    getEnv("ZALO_BOT_TOKEN", ""),
			VerifyToken: getEnv("ZALO_WEBHOOK_VERIFY_TOKEN", ""),
			WebhookURL:  getEnv("ZALO_WEBHOOK_URL", ""),
			RecipientID: getEnvAsList("ZALO_RECIPIENT_ID", []string{}),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Server.SecretKey == "" {
		return fmt.Errorf("SECRET_KEY is required")
	}

	if c.Zalo.Enabled {
		if c.Zalo.BotToken == "" {
			return fmt.Errorf("ZALO_BOT_TOKEN is required when Zalo is enabled")
		}
		if c.Zalo.VerifyToken == "" {
			return fmt.Errorf("ZALO_WEBHOOK_VERIFY_TOKEN is required when Zalo is enabled")
		}
		if c.Zalo.WebhookURL == "" {
			return fmt.Errorf("ZALO_WEBHOOK_URL is required when Zalo is enabled")
		}
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsList(key string, defaultValue []string) []string {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	return splitAndTrim(valueStr, ",")
}

func splitAndTrim(s, sep string) []string {
	parts := []string{}
	for _, part := range os.ExpandEnv(s) {
		trimmed := string(part)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}
