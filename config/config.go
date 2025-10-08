package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"go.uber.org/zap"
)

type Config struct {
	Port   string
	AppEnv string

	DBHost        string
	DBPost        string
	DBName        string
	DBUsername    string
	DBPassword    string
	DBSchema      string
	DatabaseDNS   string
	AlchemyAPIKey string
	AlchemyWSURL  string

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
}

func LoadConfig() *Config {
	zap.L().Info("[Begin] Load Config")
	cfg := &Config{
		Port:   getEnv("PORT", "8080"),
		AppEnv: getEnv("APP_ENV", "local"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPost:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_DATABASE", "SolanaListener"),
		DBUsername: getEnv("DB_USERNAME", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBSchema:   getEnv("DB_SCHEMA", "public"),
	}
	cfg.AlchemyWSURL = getEnv("ALCHEMY_WS_URL", "")
	cfg.DatabaseDNS = getEnv("DATABASE_DSN", fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUsername, cfg.DBPassword, cfg.DBHost, cfg.DBPost, cfg.DBName))

	cfg.DBMaxOpenConns = getEnvAsInt("DB_MAX_OPEN_CONNS", 25)
	cfg.DBMaxIdleConns = getEnvAsInt("DB_MAX_IDLE_CONNS", 25)
	cfg.DBConnMaxIdleTime = getEnvAsDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute)
	cfg.DBConnMaxLifetime = getEnvAsDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	return cfg
}
func getEnv(key string, defaultValue string) string {
	if value, exist := os.LookupEnv(key); exist {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err != nil {
			return n
		}
		zap.L().Warn("Invalid int env, using default", zap.String("key", key), zap.String("val", v))
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err != nil {
			return d
		}
		zap.L().Warn("Invalid duration env, using default", zap.String("key", key), zap.String("val", v))
	}
	return defaultValue
}
