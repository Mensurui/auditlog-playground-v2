package handlers

import (
	"context"
	"net/http"

	"github.com/Mensurui/auditlog-playground-v2/internal/consumer"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
	"github.com/gin-gonic/gin"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	storage  *storage.ImmuDBStorage
	consumer *consumer.RabbitMQConsumer
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(storage *storage.ImmuDBStorage, consumer *consumer.RabbitMQConsumer) *HealthHandler {
	return &HealthHandler{
		storage:  storage,
		consumer: consumer,
	}
}

// Health handles GET /health (liveness probe)
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// Ready handles GET /ready (readiness probe)
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx := context.Background()

	// Check immudb connection
	if err := h.storage.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"reason": "immudb connection failed",
			"error":  err.Error(),
		})
		return
	}

	// Check RabbitMQ connection
	if !h.consumer.IsConnected() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"reason": "rabbitmq connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ready",
		"immudb":   "connected",
		"rabbitmq": "connected",
	})
}
