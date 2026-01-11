package consumer

import (
	"fmt"
	"sync"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/config"
	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQConsumer manages RabbitMQ connection with auto-reconnection
type RabbitMQConsumer struct {
	cfg          *config.RabbitMQConfig
	conn         *amqp.Connection
	channel      *amqp.Channel
	deliveries   <-chan amqp.Delivery
	done         chan bool
	reconnecting bool
	mu           sync.RWMutex
}

// NewRabbitMQConsumer creates a new RabbitMQ consumer with auto-reconnection
func NewRabbitMQConsumer(cfg *config.RabbitMQConfig) (*RabbitMQConsumer, error) {
	consumer := &RabbitMQConsumer{
		cfg:  cfg,
		done: make(chan bool),
	}

	if err := consumer.connect(); err != nil {
		return nil, err
	}

	// Start reconnection monitor
	go consumer.monitorConnection()

	return consumer, nil
}

// connect establishes connection to RabbitMQ
func (r *RabbitMQConsumer) connect() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var err error

	// Connect to RabbitMQ
	r.conn, err = amqp.Dial(r.cfg.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	// Create channel
	r.channel, err = r.conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to create channel: %w", err)
	}

	// Set QoS (prefetch count)
	err = r.channel.Qos(
		r.cfg.PrefetchCount, // prefetch count
		0,                   // prefetch size
		false,               // global
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Start consuming
	r.deliveries, err = r.channel.Consume(
		r.cfg.Queue, // queue
		"",          // consumer tag
		false,       // auto-ack
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"queue":    r.cfg.Queue,
		"exchange": r.cfg.Exchange,
	}).Info("Connected to RabbitMQ")

	return nil
}

// monitorConnection watches for connection failures and reconnects
func (r *RabbitMQConsumer) monitorConnection() {
	for {
		select {
		case <-r.done:
			return
		default:
			// Wait for connection to close
			if r.conn != nil {
				closeChan := r.conn.NotifyClose(make(chan *amqp.Error))
				err := <-closeChan
				if err != nil {
					logger.WithFields(map[string]interface{}{
						"error": err.Error(),
					}).Warn("RabbitMQ connection lost, attempting to reconnect")

					r.reconnect()
				}
			}
		}
	}
}

// reconnect attempts to reconnect with exponential backoff
func (r *RabbitMQConsumer) reconnect() {
	r.mu.Lock()
	if r.reconnecting {
		r.mu.Unlock()
		return
	}
	r.reconnecting = true
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.reconnecting = false
		r.mu.Unlock()
	}()

	backoff := r.cfg.ReconnectDelay
	maxBackoff := 60 * time.Second

	for {
		select {
		case <-r.done:
			return
		default:
			logger.WithFields(map[string]interface{}{
				"backoff": backoff.String(),
			}).Info("Attempting to reconnect to RabbitMQ")

			if err := r.connect(); err != nil {
				logger.WithFields(map[string]interface{}{
					"error": err.Error(),
				}).Error("Failed to reconnect to RabbitMQ")

				time.Sleep(backoff)
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			} else {
				logger.Info("Successfully reconnected to RabbitMQ")
				return
			}
		}
	}
}

// GetDeliveries returns the channel of message deliveries
func (r *RabbitMQConsumer) GetDeliveries() <-chan amqp.Delivery {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.deliveries
}

// Ack acknowledges a message
func (r *RabbitMQConsumer) Ack(deliveryTag uint64) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.channel == nil {
		return fmt.Errorf("channel is nil")
	}

	return r.channel.Ack(deliveryTag, false)
}

// Nack negatively acknowledges a message (requeue)
func (r *RabbitMQConsumer) Nack(deliveryTag uint64, requeue bool) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.channel == nil {
		return fmt.Errorf("channel is nil")
	}

	return r.channel.Nack(deliveryTag, false, requeue)
}

// Reject rejects a message (send to DLQ)
func (r *RabbitMQConsumer) Reject(deliveryTag uint64) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.channel == nil {
		return fmt.Errorf("channel is nil")
	}

	return r.channel.Reject(deliveryTag, false)
}

// Close gracefully closes the RabbitMQ connection
func (r *RabbitMQConsumer) Close() error {
	close(r.done)

	r.mu.Lock()
	defer r.mu.Unlock()

	var err error
	if r.channel != nil {
		if closeErr := r.channel.Close(); closeErr != nil {
			err = closeErr
		}
	}
	if r.conn != nil {
		if closeErr := r.conn.Close(); closeErr != nil {
			err = closeErr
		}
	}

	logger.Info("Closed RabbitMQ connection")
	return err
}

// IsConnected checks if the consumer is connected
func (r *RabbitMQConsumer) IsConnected() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.conn != nil && !r.conn.IsClosed()
}
