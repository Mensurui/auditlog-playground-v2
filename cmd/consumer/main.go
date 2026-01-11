package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mensurui/auditlog-playground-v2/config"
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
	logger.Info("🚀 Starting Audit Log Consumer Service")

	// Connect to immudb
	immuStorage, err := storage.NewImmuDBStorage(&cfg.ImmuDB)
	if err != nil {
		logger.Fatal("Failed to connect to immudb: " + err.Error())
	}
	defer immuStorage.Close()

	// Connect to RabbitMQ
	rabbitConsumer, err := consumer.NewRabbitMQConsumer(&cfg.RabbitMQ)
	if err != nil {
		logger.Fatal("Failed to connect to RabbitMQ: " + err.Error())
	}
	defer rabbitConsumer.Close()

	// Create processor
	processor := consumer.NewProcessor(rabbitConsumer, immuStorage, &cfg.Consumer)

	// Start processing with context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start processor in goroutine
	go func() {
		if err := processor.Start(ctx); err != nil {
			logger.Error("Processor error: " + err.Error())
		}
	}()

	logger.WithFields(map[string]interface{}{
		"batch_size":    cfg.Consumer.BatchSize,
		"batch_timeout": cfg.Consumer.BatchTimeout.String(),
		"workers":       cfg.Consumer.Workers,
	}).Info("✅ Consumer service started successfully")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	logger.Info("🛑 Shutting down consumer service...")

	// Graceful shutdown
	cancel()
	processor.Stop()

	logger.Info("👋 Consumer service stopped")
}
