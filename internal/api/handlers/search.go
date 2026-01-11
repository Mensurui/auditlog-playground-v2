package handlers

import (
	"net/http"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/models"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
	"github.com/gin-gonic/gin"
)

// SearchHandler handles audit log search requests
type SearchHandler struct {
	storage *storage.ImmuDBStorage
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(storage *storage.ImmuDBStorage) *SearchHandler {
	return &SearchHandler{
		storage: storage,
	}
}

// SearchRequest represents a search query
type SearchRequest struct {
	ServiceOrigin string `form:"service_origin"`
	LogLevel      string `form:"log_level"`
	StartTime     string `form:"start_time"`
	EndTime       string `form:"end_time"`
	Limit         int    `form:"limit"`
}

// SearchResponse represents search results
type SearchResponse struct {
	Logs  []*models.AuditLog `json:"logs"`
	Count int                `json:"count"`
	Query SearchRequest      `json:"query"`
}

// Search handles GET /api/v1/logs
func (h *SearchHandler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid query parameters",
		})
		return
	}

	// Set default limit
	if req.Limit == 0 {
		req.Limit = 100
	}
	if req.Limit > 1000 {
		req.Limit = 1000
	}

	var logs []*models.AuditLog
	var err error

	// Search by time range if provided
	if req.StartTime != "" && req.EndTime != "" {
		startTime, err := time.Parse(time.RFC3339, req.StartTime)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid start_time format (use RFC3339)",
			})
			return
		}

		endTime, err := time.Parse(time.RFC3339, req.EndTime)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid end_time format (use RFC3339)",
			})
			return
		}

		if req.ServiceOrigin == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "service_origin is required for time range queries",
			})
			return
		}

		logs, err = h.storage.SearchByTimeRange(c.Request.Context(), req.ServiceOrigin, startTime, endTime, req.Limit)
	} else if req.ServiceOrigin != "" {
		// Search by service origin
		logs, err = h.storage.SearchByService(c.Request.Context(), req.ServiceOrigin, req.Limit)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "At least service_origin must be provided",
		})
		return
	}

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
			"query": req,
		}).Error("Failed to search audit logs")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to search audit logs",
		})
		return
	}

	// Filter by log level if provided
	if req.LogLevel != "" {
		filteredLogs := make([]*models.AuditLog, 0)
		for _, log := range logs {
			if string(log.LogLevel) == req.LogLevel {
				filteredLogs = append(filteredLogs, log)
			}
		}
		logs = filteredLogs
	}

	response := SearchResponse{
		Logs:  logs,
		Count: len(logs),
		Query: req,
	}

	logger.WithFields(map[string]interface{}{
		"count":          len(logs),
		"service_origin": req.ServiceOrigin,
		"log_level":      req.LogLevel,
	}).Info("Search completed")

	c.JSON(http.StatusOK, response)
}

// GetByID handles GET /api/v1/logs/:id
func (h *SearchHandler) GetByID(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "key parameter is required",
		})
		return
	}

	log, err := h.storage.Get(c.Request.Context(), key)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
			"key":   key,
		}).Error("Failed to get audit log")

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Audit log not found",
		})
		return
	}

	c.JSON(http.StatusOK, log)
}
