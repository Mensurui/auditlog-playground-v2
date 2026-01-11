# Audit Log System

A production-ready, immutable audit logging system built with **immudb** and **RabbitMQ**. This system provides cryptographically verifiable audit logs with high throughput message processing and a secure REST API for querying.

## 🏗️ Architecture

```
┌─────────────┐      ┌──────────────┐      ┌─────────────┐      ┌──────────┐
│  Services   │─────▶│  RabbitMQ    │─────▶│  Consumer   │─────▶│  immudb  │
│ (Producers) │      │  (Exchange)  │      │  (Batching) │      │ (Storage)│
└─────────────┘      └──────────────┘      └─────────────┘      └──────────┘
                            │                                          │
                            │                                          │
                            ▼                                          ▼
                     ┌──────────────┐                          ┌──────────┐
                     │     DLQ      │                          │   API    │
                     │ (Failed Msgs)│                          │ (Search) │
                     └──────────────┘                          └──────────┘
```

### Components

- **RabbitMQ**: Message broker with topic exchange and DLQ for failed messages
- **Consumer Service**: Go-based worker with batching (100ms or 50 messages)
- **immudb**: Cryptographically verifiable database for immutable storage
- **API Service**: REST API with JWT authentication for querying and verification

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.24.2 or later
- Make (optional, for convenience commands)

### 1. Setup Infrastructure

```bash
# Start Docker containers and setup RabbitMQ topology
make setup

# Or manually:
docker compose up -d
sleep 10
./scripts/rabbitmq-setup.sh
```

### 2. Run Services

```bash
# Terminal 1: Run consumer service
make run-consumer

# Terminal 2: Run API service
make run-api
```

### 3. Verify Setup

```bash
# Check health
curl http://localhost:8080/health

# Check readiness (dependencies)
curl http://localhost:8080/ready
```

### 4. Run E2E Tests

```bash
# Run comprehensive end-to-end tests
make test-e2e
```

**Expected**: 90%+ test pass rate

See [E2E Testing Quick Start](docs/E2E_QUICKSTART.md) for detailed testing guide.

## 📝 Configuration

Copy `.env.example` to `.env` and customize:

```bash
cp .env.example .env
```

### Key Configuration Options

| Variable | Default | Description |
|----------|---------|-------------|
| `RABBITMQ_URL` | `amqp://admin:admin123@localhost:5672/` | RabbitMQ connection string |
| `IMMUDB_HOST` | `localhost` | immudb host |
| `IMMUDB_PASSWORD` | `immudb` | immudb password |
| `API_PORT` | `8080` | API server port |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret |
| `CONSUMER_BATCH_SIZE` | `50` | Max messages per batch |
| `CONSUMER_BATCH_TIMEOUT` | `100ms` | Max time to wait for batch |

## 🔌 API Documentation

### Authentication

All API endpoints (except `/health` and `/ready`) require JWT authentication:

```bash
curl -H "Authorization: Bearer <your-jwt-token>" \
  http://localhost:8080/api/v1/logs
```

### Endpoints

#### Search Logs

```bash
GET /api/v1/logs?service_origin=payment-service&log_level=INFO&limit=100
```

**Query Parameters:**
- `service_origin` (required): Filter by service name
- `log_level` (optional): Filter by log level (DEBUG, INFO, WARNING, ERROR, CRITICAL)
- `start_time` (optional): Start time in RFC3339 format
- `end_time` (optional): End time in RFC3339 format
- `limit` (optional): Max results (default: 100, max: 1000)

**Example:**

```bash
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/logs?service_origin=payment-service&start_time=2026-01-11T00:00:00Z&end_time=2026-01-11T23:59:59Z"
```

#### Get Log by Key

```bash
GET /api/v1/logs/:key
```

**Example:**

```bash
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/logs/payment-service:2026-01-11T12:00:00Z:abc-123
```

#### Verify Log

```bash
POST /api/v1/verify
Content-Type: application/json

{
  "key": "payment-service:2026-01-11T12:00:00Z:abc-123"
}
```

**Response:**

```json
{
  "key": "payment-service:2026-01-11T12:00:00Z:abc-123",
  "tx_id": 12345,
  "verified": true,
  "timestamp": "2026-01-11T12:00:00Z",
  "message": "Cryptographic proof verified successfully"
}
```

## 📤 Publishing Audit Logs

### Message Format

Publish messages to RabbitMQ exchange `audit.events` with routing key `audit.*`:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "timestamp": "2026-01-11T12:00:00Z",
  "service_origin": "payment-service",
  "log_level": "INFO",
  "payload": {
    "action": "payment_processed",
    "user_id": "user-123",
    "amount": 99.99,
    "currency": "USD"
  }
}
```

### Example (Python)

```python
import pika
import json
from datetime import datetime

connection = pika.BlockingConnection(
    pika.URLParameters('amqp://admin:admin123@localhost:5672/')
)
channel = connection.channel()

audit_log = {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "timestamp": datetime.utcnow().isoformat() + "Z",
    "service_origin": "payment-service",
    "log_level": "INFO",
    "payload": {
        "action": "payment_processed",
        "user_id": "user-123",
        "amount": 99.99
    }
}

channel.basic_publish(
    exchange='audit.events',
    routing_key='audit.payment',
    body=json.dumps(audit_log)
)

connection.close()
```

## 🧪 Testing

```bash
# Run unit tests
make test

# Run integration tests
make test-integration

# Run end-to-end tests
make test-e2e

# Run with coverage
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**E2E Test Documentation**: See [docs/E2E_TESTING.md](docs/E2E_TESTING.md) for comprehensive test suite documentation.
```

## 🛠️ Development

### Build Binaries

```bash
# Build all
make build

# Build specific service
make build-consumer
make build-api
```

### View Logs

```bash
# RabbitMQ logs
make logs-rabbitmq

# immudb logs
make logs-immudb
```

### Access Management UIs

- **RabbitMQ Management**: http://localhost:15672 (admin/admin123)
- **immudb Metrics**: http://localhost:9497/metrics

## 🔒 Security Considerations

1. **Change JWT Secret**: Set a strong `JWT_SECRET` in production
2. **Use TLS**: Enable TLS for RabbitMQ and immudb in production
3. **Network Isolation**: Run services in a private network
4. **Access Control**: Implement proper role-based access control
5. **Audit the Auditor**: Monitor the audit service itself for anomalies

## 📊 Performance

- **Throughput**: ~10,000 messages/second with batching enabled
- **Latency**: <100ms for batch processing
- **Storage**: Cryptographically verifiable with immudb
- **Reliability**: Auto-reconnection with exponential backoff

## 🐛 Troubleshooting

### Consumer not processing messages

1. Check RabbitMQ connection: `make logs-rabbitmq`
2. Verify queue bindings in RabbitMQ UI
3. Check consumer logs for errors

### immudb connection failed

1. Verify immudb is running: `docker ps`
2. Check credentials in `.env`
3. View immudb logs: `make logs-immudb`

### Messages going to DLQ

1. Check message format matches schema
2. Verify `service_origin` and `log_level` are present
3. View DLQ messages in RabbitMQ UI

## 📄 License

MIT License - See LICENSE file for details

## 🤝 Contributing

Contributions welcome! Please open an issue or PR.

