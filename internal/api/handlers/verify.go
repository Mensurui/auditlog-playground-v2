package handlers

import (
	"net/http"

	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
	"github.com/gin-gonic/gin"
)

// VerifyHandler handles cryptographic verification requests
type VerifyHandler struct {
	storage *storage.ImmuDBStorage
}

// NewVerifyHandler creates a new verify handler
func NewVerifyHandler(storage *storage.ImmuDBStorage) *VerifyHandler {
	return &VerifyHandler{
		storage: storage,
	}
}

// VerifyRequest represents a verification request
type VerifyRequest struct {
	Key string `json:"key" binding:"required"`
}

// Verify handles POST /api/v1/verify
func (h *VerifyHandler) Verify(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "key is required",
		})
		return
	}

	proof, err := h.storage.VerifyLog(c.Request.Context(), req.Key)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
			"key":   req.Key,
		}).Error("Failed to verify audit log")

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Failed to verify audit log",
		})
		return
	}

	logger.WithFields(map[string]interface{}{
		"key":      req.Key,
		"tx_id":    proof.TxID,
		"verified": proof.Verified,
	}).Info("Verification completed")

	c.JSON(http.StatusOK, gin.H{
		"key":       proof.Key,
		"tx_id":     proof.TxID,
		"verified":  proof.Verified,
		"timestamp": proof.Timestamp,
		"message":   "Cryptographic proof verified successfully",
	})
}
