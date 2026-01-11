package consumer

import (
	"context"
	"sync"
	"time"

	"github.com/Mensurui/auditlog-playground-v2/config"
	"github.com/Mensurui/auditlog-playground-v2/internal/logger"
	"github.com/Mensurui/auditlog-playground-v2/internal/models"
	"github.com/Mensurui/auditlog-playground-v2/internal/storage"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Processor handles message processing with batching and validation
type Processor struct {
	consumer *RabbitMQConsumer
	storage  *storage.ImmuDBStorage
	cfg      *config.ConsumerConfig
	batch    []*batchItem
	batchMu  sync.Mutex
	done     chan bool
	stopOnce sync.Once
}

type batchItem struct {
	log      *models.AuditLog
	delivery amqp.Delivery
}

// NewProcessor creates a new message processor
func NewProcessor(consumer *RabbitMQConsumer, storage *storage.ImmuDBStorage, cfg *config.ConsumerConfig) *Processor {
	return &Processor{
		consumer: consumer,
		storage:  storage,
		cfg:      cfg,
		batch:    make([]*batchItem, 0, cfg.BatchSize),
		done:     make(chan bool),
	}
}

// Start begins processing messages with batching
func (p *Processor) Start(ctx context.Context) error {
	logger.WithFields(map[string]interface{}{
		"batch_size":    p.cfg.BatchSize,
		"batch_timeout": p.cfg.BatchTimeout.String(),
		"workers":       p.cfg.Workers,
	}).Info("Starting message processor")

	// Start batch flush timer
	ticker := time.NewTicker(p.cfg.BatchTimeout)
	defer ticker.Stop()

	// Create worker pool
	var wg sync.WaitGroup
	deliveries := p.consumer.GetDeliveries()

	for i := 0; i < p.cfg.Workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			p.worker(ctx, workerID, deliveries)
		}(i)
	}

	// Batch flush loop
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-p.done:
				return
			case <-ticker.C:
				p.flushBatch(ctx)
			}
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()
	p.Stop()

	// Flush remaining batch
	p.flushBatch(context.Background())

	wg.Wait()
	logger.Info("Message processor stopped")
	return nil
}

// worker processes individual messages
func (p *Processor) worker(ctx context.Context, workerID int, deliveries <-chan amqp.Delivery) {
	logger.WithFields(map[string]interface{}{
		"worker_id": workerID,
	}).Debug("Worker started")

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.done:
			return
		case delivery, ok := <-deliveries:
			if !ok {
				logger.WithFields(map[string]interface{}{
					"worker_id": workerID,
				}).Warn("Delivery channel closed")
				return
			}

			p.processMessage(ctx, delivery)
		}
	}
}

// processMessage handles a single message
func (p *Processor) processMessage(ctx context.Context, delivery amqp.Delivery) {
	// Unmarshal the message
	log, err := models.FromJSON(delivery.Body)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
			"body":  string(delivery.Body),
		}).Error("Failed to unmarshal message")

		// Reject invalid JSON (send to DLQ)
		if rejectErr := p.consumer.Reject(delivery.DeliveryTag); rejectErr != nil {
			logger.WithFields(map[string]interface{}{
				"error": rejectErr.Error(),
			}).Error("Failed to reject message")
		}
		return
	}

	// Validate the audit log
	if err := log.Validate(); err != nil {
		logger.WithFields(map[string]interface{}{
			"error":     err.Error(),
			"log_id":    log.ID,
			"service":   log.ServiceOrigin,
			"log_level": log.LogLevel,
		}).Warn("Message validation failed")

		// Reject invalid message (send to DLQ)
		if rejectErr := p.consumer.Reject(delivery.DeliveryTag); rejectErr != nil {
			logger.WithFields(map[string]interface{}{
				"error": rejectErr.Error(),
			}).Error("Failed to reject message")
		}
		return
	}

	// Add to batch
	p.addToBatch(log, delivery)
}

// addToBatch adds a message to the batch
func (p *Processor) addToBatch(log *models.AuditLog, delivery amqp.Delivery) {
	p.batchMu.Lock()
	defer p.batchMu.Unlock()

	p.batch = append(p.batch, &batchItem{
		log:      log,
		delivery: delivery,
	})

	// Flush if batch is full
	if len(p.batch) >= p.cfg.BatchSize {
		go p.flushBatch(context.Background())
	}
}

// flushBatch persists the current batch to immudb
func (p *Processor) flushBatch(ctx context.Context) {
	p.batchMu.Lock()
	if len(p.batch) == 0 {
		p.batchMu.Unlock()
		return
	}

	// Take ownership of current batch
	currentBatch := p.batch
	p.batch = make([]*batchItem, 0, p.cfg.BatchSize)
	p.batchMu.Unlock()

	// Extract logs
	logs := make([]*models.AuditLog, len(currentBatch))
	for i, item := range currentBatch {
		logs[i] = item.log
	}

	// Store batch in immudb
	txIDs, err := p.storage.StoreBatch(ctx, logs)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error":      err.Error(),
			"batch_size": len(currentBatch),
		}).Error("Failed to store batch in immudb")

		// Nack all messages (requeue for retry)
		for _, item := range currentBatch {
			if nackErr := p.consumer.Nack(item.delivery.DeliveryTag, true); nackErr != nil {
				logger.WithFields(map[string]interface{}{
					"error": nackErr.Error(),
				}).Error("Failed to nack message")
			}
		}
		return
	}

	// Ack all messages
	for i, item := range currentBatch {
		if ackErr := p.consumer.Ack(item.delivery.DeliveryTag); ackErr != nil {
			logger.WithFields(map[string]interface{}{
				"error": ackErr.Error(),
			}).Error("Failed to ack message")
		} else {
			logger.WithFields(map[string]interface{}{
				"log_id":  item.log.ID,
				"tx_id":   txIDs[i],
				"service": item.log.ServiceOrigin,
			}).Debug("Message processed successfully")
		}
	}

	logger.WithFields(map[string]interface{}{
		"batch_size": len(currentBatch),
		"tx_count":   len(txIDs),
	}).Info("Batch flushed successfully")
}

// Stop gracefully stops the processor
func (p *Processor) Stop() {
	p.stopOnce.Do(func() {
		close(p.done)
	})
}
