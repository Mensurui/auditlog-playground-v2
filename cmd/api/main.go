package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/config"
	"github.com/Mensurui/auditlog-playground-v2/internal/api"
	"github.com/Mensurui/auditlog-playground-v2/internal/consumer"
	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// Initialize logger
	logger.Init(cfg.Logger.Level, cfg.Logger.Format)
	logger.Info("🚀 Starting Audit Log API Service")

	// Connect to immudb
	immuStorage, err := storage.NewImmuDBStorage(&cfg.ImmuDB)
	if err != nil {
		logger.Fatal("Failed to connect to immudb: " + err.Error())
	}
	defer immuStorage.Close()

	// Connect to RabbitMQ (for health checks)
	rabbitConsumer, err := consumer.NewRabbitMQConsumer(&cfg.RabbitMQ)
	if err != nil {
		logger.Fatal("Failed to connect to RabbitMQ: " + err.Error())
	}
	defer rabbitConsumer.Close()

	// Create API server
	server := api.NewServer(&cfg.API, immuStorage, rabbitConsumer)

	// Start server in goroutine
	go func() {
		if err := server.Start(); err != nil {
			logger.Fatal("Server error: " + err.Error())
		}
	}()

	logger.WithFields(map[string]interface{}{
		"port": cfg.API.Port,
	}).Info("✅ API service started successfully")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	logger.Info("🛑 Shutting down API service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Stop(ctx); err != nil {
		logger.Error("Error during shutdown: " + err.Error())
	}

	logger.Info("👋 API service stopped")
}
