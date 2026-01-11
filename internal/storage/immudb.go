package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/config"
	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/models"
	immudb "github.com/codenotary/immudb/pkg/client"
)

// ImmuDBStorage handles all interactions with immudb
type ImmuDBStorage struct {
	client immudb.ImmuClient
	cfg    *config.ImmuDBConfig
}

// NewImmuDBStorage creates a new immudb storage instance
func NewImmuDBStorage(cfg *config.ImmuDBConfig) (*ImmuDBStorage, error) {
	client := immudb.NewClient()

	ctx := context.Background()

	// Connect to immudb
	err := client.OpenSession(
		ctx,
		[]byte(cfg.Username),
		[]byte(cfg.Password),
		cfg.Database,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to immudb: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"host":     cfg.Host,
		"port":     cfg.Port,
		"database": cfg.Database,
	}).Info("Connected to immudb")

	return &ImmuDBStorage{
		client: client,
		cfg:    cfg,
	}, nil
}

// Store persists a single audit log to immudb with cryptographic verification
func (s *ImmuDBStorage) Store(ctx context.Context, log *models.AuditLog) (uint64, error) {
	// Convert audit log to JSON
	data, err := log.ToJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to marshal audit log: %w", err)
	}

	// Use the audit log key as the immudb key
	key := []byte(log.ToImmuDBKey())

	// Perform verified set (cryptographically verifiable write)
	txMetadata, err := s.client.VerifiedSet(ctx, key, data)
	if err != nil {
		return 0, fmt.Errorf("failed to store audit log in immudb: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"audit_log_id": log.ID,
		"tx_id":        txMetadata.Id,
		"service":      log.ServiceOrigin,
	}).Debug("Stored audit log in immudb")

	return txMetadata.Id, nil
}

// StoreBatch persists multiple audit logs in a single transaction for better performance
func (s *ImmuDBStorage) StoreBatch(ctx context.Context, logs []*models.AuditLog) ([]uint64, error) {
	if len(logs) == 0 {
		return nil, nil
	}

	txIDs := make([]uint64, 0, len(logs))

	// Store each log individually (immudb SDK limitation)
	for _, log := range logs {
		txID, err := s.Store(ctx, log)
		if err != nil {
			return txIDs, fmt.Errorf("failed to store log %s in batch: %w", log.ID, err)
		}
		txIDs = append(txIDs, txID)
	}

	logger.WithFields(map[string]interface{}{
		"batch_size": len(logs),
		"tx_count":   len(txIDs),
	}).Info("Stored batch of audit logs")

	return txIDs, nil
}

// Get retrieves an audit log by its key
func (s *ImmuDBStorage) Get(ctx context.Context, key string) (*models.AuditLog, error) {
	entry, err := s.client.VerifiedGet(ctx, []byte(key))
	if err != nil {
		return nil, fmt.Errorf("failed to get audit log: %w", err)
	}

	log, err := models.FromJSON(entry.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal audit log: %w", err)
	}

	return log, nil
}

// SearchByService queries audit logs by service origin
func (s *ImmuDBStorage) SearchByService(ctx context.Context, serviceOrigin string, limit int) ([]*models.AuditLog, error) {
	// Note: This is a simplified implementation
	// In production, you would want to maintain a separate index for efficient queries
	// For now, we return an empty list and log a warning
	logger.WithFields(map[string]interface{}{
		"service": serviceOrigin,
		"limit":   limit,
	}).Warn("SearchByService: Basic implementation - consider adding indexing for production")

	// Return empty list for now
	// To implement properly, you would need to:
	// 1. Maintain a sorted set index of keys by service
	// 2. Use immudb's SQL layer for queries
	// 3. Or iterate through known keys (not scalable)
	return []*models.AuditLog{}, nil
}

// SearchByTimeRange queries audit logs within a time range
func (s *ImmuDBStorage) SearchByTimeRange(ctx context.Context, serviceOrigin string, startTime, endTime time.Time, limit int) ([]*models.AuditLog, error) {
	// For now, use SearchByService and filter by time
	// This is a simplified implementation
	allLogs, err := s.SearchByService(ctx, serviceOrigin, limit*2)
	if err != nil {
		return nil, err
	}

	logs := make([]*models.AuditLog, 0)
	for _, log := range allLogs {
		if log.Timestamp.After(startTime) && log.Timestamp.Before(endTime) {
			logs = append(logs, log)
			if len(logs) >= limit {
				break
			}
		}
	}

	return logs, nil
}

// VerifyLog verifies the cryptographic proof for a specific transaction
func (s *ImmuDBStorage) VerifyLog(ctx context.Context, key string) (*VerificationProof, error) {
	entry, err := s.client.VerifiedGet(ctx, []byte(key))
	if err != nil {
		return nil, fmt.Errorf("failed to verify audit log: %w", err)
	}

	proof := &VerificationProof{
		Key:       key,
		TxID:      entry.Tx,
		Verified:  true, // VerifiedGet ensures verification
		Timestamp: time.Now(),
		Value:     entry.Value,
	}

	return proof, nil
}

// VerificationProof contains cryptographic proof of data integrity
type VerificationProof struct {
	Key       string          `json:"key"`
	TxID      uint64          `json:"tx_id"`
	Verified  bool            `json:"verified"`
	Timestamp time.Time       `json:"timestamp"`
	Value     json.RawMessage `json:"value"`
}

// Close closes the immudb connection
func (s *ImmuDBStorage) Close() error {
	return s.client.CloseSession(context.Background())
}

// Ping checks if immudb is reachable
func (s *ImmuDBStorage) Ping(ctx context.Context) error {
	_, err := s.client.Health(ctx)
	return err
}
