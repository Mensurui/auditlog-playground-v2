package models

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// LogLevel represents the severity of the audit log
type LogLevel string

const (
	LogLevelDebug   LogLevel = "DEBUG"
	LogLevelInfo    LogLevel = "INFO"
	LogLevelWarning LogLevel = "WARNING"
	LogLevelError   LogLevel = "ERROR"
	LogLevelCritical LogLevel = "CRITICAL"
)

// AuditLog represents the base schema for all audit logs
// This enforces the core requirements for immutable audit logging
type AuditLog struct {
	// ID is a unique identifier for this audit log entry
	ID string `json:"id"`
	
	// Timestamp is when the event occurred (RFC3339 format, UTC)
	Timestamp time.Time `json:"timestamp"`
	
	// ServiceOrigin identifies which service generated this log
	ServiceOrigin string `json:"service_origin"`
	
	// LogLevel indicates the severity of the event
	LogLevel LogLevel `json:"log_level"`
	
	// Payload contains the actual audit data (flexible JSON structure)
	// This allows each service to store whatever data they need
	Payload json.RawMessage `json:"payload"`
}

// NewAuditLog creates a new audit log with generated ID and current timestamp
func NewAuditLog(serviceOrigin string, logLevel LogLevel, payload json.RawMessage) *AuditLog {
	return &AuditLog{
		ID:            uuid.New().String(),
		Timestamp:     time.Now().UTC(),
		ServiceOrigin: serviceOrigin,
		LogLevel:      logLevel,
		Payload:       payload,
	}
}

// Validate checks if the audit log meets the minimum requirements
func (a *AuditLog) Validate() error {
	if a.ID == "" {
		return errors.New("audit log ID is required")
	}
	
	if a.Timestamp.IsZero() {
		return errors.New("audit log timestamp is required")
	}
	
	if a.ServiceOrigin == "" {
		return errors.New("service_origin is required")
	}
	
	if a.LogLevel == "" {
		return errors.New("log_level is required")
	}
	
	// Validate that LogLevel is one of the allowed values
	switch a.LogLevel {
	case LogLevelDebug, LogLevelInfo, LogLevelWarning, LogLevelError, LogLevelCritical:
		// Valid log level
	default:
		return errors.New("invalid log_level: must be DEBUG, INFO, WARNING, ERROR, or CRITICAL")
	}
	
	if len(a.Payload) == 0 {
		return errors.New("payload cannot be empty")
	}
	
	// Validate that Payload is valid JSON
	var temp interface{}
	if err := json.Unmarshal(a.Payload, &temp); err != nil {
		return errors.New("payload must be valid JSON")
	}
	
	return nil
}

// ToJSON converts the audit log to JSON bytes
func (a *AuditLog) ToJSON() ([]byte, error) {
	return json.Marshal(a)
}

// FromJSON parses JSON bytes into an AuditLog
func FromJSON(data []byte) (*AuditLog, error) {
	var log AuditLog
	if err := json.Unmarshal(data, &log); err != nil {
		return nil, err
	}
	return &log, nil
}

// ToImmuDBKey generates a unique key for storing in immudb
// Format: service_origin:timestamp:id
func (a *AuditLog) ToImmuDBKey() string {
	return a.ServiceOrigin + ":" + a.Timestamp.Format(time.RFC3339) + ":" + a.ID
}
