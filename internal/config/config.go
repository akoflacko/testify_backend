package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	AppEnv string
	DB     DBConfig
	SMS    SMSConfig
	Server ServerConfig
	JWT    JWTConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	Schema   string
}

type SMSConfig struct {
	Login    string
	Password string
	BaseURL  string
}

type ServerConfig struct {
	Host string
	Port string
}

// Config defines JWT configuration options
type JWTConfig struct {
	AccessSecret         string
	RefreshSecret        string
	AccessDuration       time.Duration
	RefreshDuration      time.Duration
	Issuer               string
	EnableRotation       bool // Whether to rotate secrets periodically
	TokenRevocationCheck bool // Check if token has been revoked
}

func LoadConfig() *Config {
	return &Config{
		AppEnv: getEnv("APP_ENV", "development"),
		DB: DBConfig{
			Host:     mustEnv("DB_HOST"),
			Port:     mustEnv("DB_PORT"),
			User:     mustEnv("DB_USERNAME"),
			Password: mustEnv("DB_PASSWORD"),
			Name:     mustEnv("DB_DATABASE"),
			Schema:   getEnv("DB_SCHEMA", "public"),
		},
		SMS: SMSConfig{
			Login:    mustEnv("SMSC_LOGIN"),
			Password: mustEnv("SMSC_PASSWORD"),
			BaseURL:  getEnv("SMSC_URL", "https://smsc.kz/sys/send.php"),
		},
		Server: ServerConfig{
			Host: getEnv("HOST", "localhost"),
			Port: getEnv("PORT", "8080"),
		},
		JWT: JWTConfig{
			AccessSecret:         mustEnv("JWT_ACCESS_SECRET"),
			RefreshSecret:        mustEnv("JWT_REFRESH_SECRET"),
			AccessDuration:       time.Hour * 24,      // 24 hours
			RefreshDuration:      time.Hour * 24 * 30, // 30 days
			Issuer:               getEnv("JWT_ISSUER", "testify"),
			EnableRotation:       getEnv("JWT_ENABLE_ROTATION", "false") == "true",
			TokenRevocationCheck: getEnv("JWT_TOKEN_REVOCATION_CHECK", "false") == "true",
		},
	}
}

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("Environment variable %s is required but not set", key)
	}
	return val
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
