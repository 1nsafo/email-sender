package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort        string
	ShutdownTimeout time.Duration
	Postgres        PostgresConfig
	SMTP            SMTPConfig
	Relay           RelayConfig
	Sender          SenderConfig
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	MaxConns int
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		p.User, p.Password, p.Host, p.Port, p.DBName)
}

type SMTPConfig struct {
	Host    string
	Port    string
	From    string
	Timeout time.Duration
}

type RelayConfig struct {
	Interval time.Duration
	Batch    int
}

type SenderConfig struct {
	Interval   time.Duration
	Batch      int
	Workers    int
	MaxRetries int
	RatePerSec float64
	RateBurst  int
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort:        getEnv("HTTP_PORT", ":8082"),
		ShutdownTimeout: getDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5435"),
			User:     getEnv("POSTGRES_USER", "app"),
			Password: getEnv("POSTGRES_PASSWORD", "secret"),
			DBName:   getEnv("POSTGRES_DB", "mailer"),
			MaxConns: getInt("POSTGRES_MAX_CONNS", 10),
		},
		SMTP: SMTPConfig{
			Host:    getEnv("SMTP_HOST", "localhost"),
			Port:    getEnv("SMTP_PORT", "1025"),
			From:    getEnv("SMTP_FROM", "noreply@example.com"),
			Timeout: getDuration("SMTP_TIMEOUT", 10*time.Second),
		},
		Relay: RelayConfig{
			Interval: getDuration("RELAY_INTERVAL", 2*time.Second),
			Batch:    getInt("RELAY_BATCH", 50),
		},
		Sender: SenderConfig{
			Interval:   getDuration("SENDER_INTERVAL", 3*time.Second),
			Batch:      getInt("SENDER_BATCH", 20),
			Workers:    getInt("SENDER_WORKERS", 3),
			MaxRetries: getInt("SENDER_MAX_RETRIES", 3),
			RatePerSec: getFloat("SENDER_RATE_PER_SEC", 10),
			RateBurst:  getInt("SENDER_RATE_BURST", 20),
		},
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

func getInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getFloat(key string, def float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}