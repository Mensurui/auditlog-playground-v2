package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/config"
	"github.com/Mensurui/auditlog-playground-v2/internal/api/handlers"
	"github.com/Mensurui/auditlog-playground-v2/internal/api/middleware"
	"github.com/Mensurui/auditlog-playground-v2/internal/consumer"
	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
	"github.com/gin-gonic/gin"
)

// Server represents the HTTP API server
type Server struct {
	router   *gin.Engine
	server   *http.Server
	cfg      *config.APIConfig
	storage  *storage.ImmuDBStorage
	consumer *consumer.RabbitMQConsumer
}

// NewServer creates a new API server
func NewServer(cfg *config.APIConfig, storage *storage.ImmuDBStorage, consumer *consumer.RabbitMQConsumer) *Server {
	// Set Gin mode
	if logger.Log.Level.String() == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(logger.GinLogger())
	router.Use(middleware.CORSMiddleware())

	s := &Server{
		router:   router,
		cfg:      cfg,
		storage:  storage,
		consumer: consumer,
	}

	s.setupRoutes()

	return s
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	// Health checks (no auth required)
	healthHandler := handlers.NewHealthHandler(s.storage, s.consumer)
	s.router.GET("/health", healthHandler.Health)
	s.router.GET("/ready", healthHandler.Ready)

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		// Protected routes (require authentication)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(s.cfg.JWTSecret))
		{
			// Search endpoints
			searchHandler := handlers.NewSearchHandler(s.storage)
			protected.GET("/logs", searchHandler.Search)
			protected.GET("/logs/:key", searchHandler.GetByID)

			// Verification endpoint
			verifyHandler := handlers.NewVerifyHandler(s.storage)
			protected.POST("/verify", verifyHandler.Verify)
		}
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)

	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  s.cfg.Timeout,
		WriteTimeout: s.cfg.Timeout,
		IdleTimeout:  120 * time.Second,
	}

	logger.WithFields(map[string]interface{}{
		"port": s.cfg.Port,
	}).Info("Starting API server")

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	logger.Info("Stopping API server")
	return s.server.Shutdown(ctx)
}
