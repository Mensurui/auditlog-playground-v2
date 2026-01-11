package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the audit logging system
type Config struct {
	RabbitMQ RabbitMQConfig
	ImmuDB   ImmuDBConfig
	API      APIConfig
	Consumer ConsumerConfig
	Logger   LoggerConfig
}

// RabbitMQConfig contains RabbitMQ connection settings
type RabbitMQConfig struct {
	URL            string
	Exchange       string
	Queue          string
	DLX            string
	DLQ            string
	RoutingKey     string
	ReconnectDelay time.Duration
	PrefetchCount  int
}

// ImmuDBConfig contains immudb connection settings
type ImmuDBConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
}

// APIConfig contains API server settings
type APIConfig struct {
	Port      int
	JWTSecret string
	Timeout   time.Duration
}

// ConsumerConfig contains consumer-specific settings
type ConsumerConfig struct {
	BatchSize    int
	BatchTimeout time.Duration
	Workers      int
}

// LoggerConfig contains logging settings
type LoggerConfig struct {
	Level  string
	Format string // json or text
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	cfg := &Config{
		RabbitMQ: RabbitMQConfig{
			URL:            getEnv("RABBITMQ_URL", "amqp://admin:admin123@localhost:5672/"),
			Exchange:       getEnv("RABBITMQ_EXCHANGE", "audit.events"),
			Queue:          getEnv("RABBITMQ_QUEUE", "audit.service.storage"),
			DLX:            getEnv("RABBITMQ_DLX", "audit.events.failed"),
			DLQ:            getEnv("RABBITMQ_DLQ", "audit.service.storage.dlq"),
			RoutingKey:     getEnv("RABBITMQ_ROUTING_KEY", "audit.#"),
			ReconnectDelay: getDurationEnv("RABBITMQ_RECONNECT_DELAY", 5*time.Second),
			PrefetchCount:  getIntEnv("RABBITMQ_PREFETCH_COUNT", 10),
		},
		ImmuDB: ImmuDBConfig{
			Host:     getEnv("IMMUDB_HOST", "localhost"),
			Port:     getIntEnv("IMMUDB_PORT", 3322),
			Username: getEnv("IMMUDB_USERNAME", "immudb"),
			Password: getEnv("IMMUDB_PASSWORD", "immudb"),
			Database: getEnv("IMMUDB_DATABASE", "audit_logs"),
		},
		API: APIConfig{
			Port:      getIntEnv("API_PORT", 8080),
			JWTSecret: getEnv("JWT_SECRET", "change-me-in-production"),
			Timeout:   getDurationEnv("API_TIMEOUT", 30*time.Second),
		},
		Consumer: ConsumerConfig{
			BatchSize:    getIntEnv("CONSUMER_BATCH_SIZE", 50),
			BatchTimeout: getDurationEnv("CONSUMER_BATCH_TIMEOUT", 100*time.Millisecond),
			Workers:      getIntEnv("CONSUMER_WORKERS", 5),
		},
		Logger: LoggerConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.RabbitMQ.URL == "" {
		return fmt.Errorf("RABBITMQ_URL is required")
	}
	if c.ImmuDB.Host == "" {
		return fmt.Errorf("IMMUDB_HOST is required")
	}
	if c.ImmuDB.Password == "" {
		return fmt.Errorf("IMMUDB_PASSWORD is required")
	}
	if c.API.JWTSecret == "change-me-in-production" {
		fmt.Println("⚠️  WARNING: Using default JWT secret. Set JWT_SECRET in production!")
	}
	if c.Consumer.BatchSize < 1 {
		return fmt.Errorf("CONSUMER_BATCH_SIZE must be at least 1")
	}
	return nil
}

// Helper functions to read environment variables with defaults

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
