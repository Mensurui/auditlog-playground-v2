package logger

import (
	"io"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

// Init initializes the global logger
func Init(level, format string) {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)

	// Set log level
	switch strings.ToLower(level) {
	case "debug":
		Log.SetLevel(logrus.DebugLevel)
	case "info":
		Log.SetLevel(logrus.InfoLevel)
	case "warn", "warning":
		Log.SetLevel(logrus.WarnLevel)
	case "error":
		Log.SetLevel(logrus.ErrorLevel)
	default:
		Log.SetLevel(logrus.InfoLevel)
	}

	// Set log format
	if format == "json" {
		Log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
			},
		})
	} else {
		Log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}
}

// WithField adds a single field to the log entry
func WithField(key string, value interface{}) *logrus.Entry {
	return Log.WithField(key, value)
}

// WithFields adds multiple fields to the log entry
func WithFields(fields logrus.Fields) *logrus.Entry {
	return Log.WithFields(fields)
}

// GinLogger returns a Gin middleware for logging HTTP requests
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Suppress Gin's default logging
		gin.DefaultWriter = io.Discard

		// Process request
		c.Next()

		// Log after request
		Log.WithFields(logrus.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"ip":         c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
			"latency_ms": c.Writer.Size(),
		}).Info("HTTP request")
	}
}

// Debug logs a debug message
func Debug(msg string) {
	Log.Debug(msg)
}

// Info logs an info message
func Info(msg string) {
	Log.Info(msg)
}

// Warn logs a warning message
func Warn(msg string) {
	Log.Warn(msg)
}

// Error logs an error message
func Error(msg string) {
	Log.Error(msg)
}

// Fatal logs a fatal message and exits
func Fatal(msg string) {
	Log.Fatal(msg)
}
