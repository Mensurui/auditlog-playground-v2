#!/bin/bash

# RabbitMQ Topology Setup Script
# This script configures the exchange, queues, and bindings for the audit logging system

set -e

RABBITMQ_HOST="${RABBITMQ_HOST:-localhost}"
RABBITMQ_PORT="${RABBITMQ_PORT:-15672}"
RABBITMQ_USER="${RABBITMQ_USER:-admin}"
RABBITMQ_PASS="${RABBITMQ_PASS:-admin123}"

BASE_URL="http://${RABBITMQ_HOST}:${RABBITMQ_PORT}/api"
VHOST="%2f"

echo "🐰 Setting up RabbitMQ topology for Audit Logging System..."

# Wait for RabbitMQ to be ready
echo "⏳ Waiting for RabbitMQ to be ready..."
until curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" "${BASE_URL}/overview" > /dev/null; do
    echo "   RabbitMQ is not ready yet, retrying in 2 seconds..."
    sleep 2
done
echo "✅ RabbitMQ is ready!"

# Declare Dead Letter Exchange (DLX)
echo "📮 Creating Dead Letter Exchange: audit.events.failed"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X PUT \
    -H "content-type:application/json" \
    -d '{"type":"topic","durable":true}' \
    "${BASE_URL}/exchanges/${VHOST}/audit.events.failed"

# Declare Dead Letter Queue
echo "📮 Creating Dead Letter Queue: audit.service.storage.dlq"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X PUT \
    -H "content-type:application/json" \
    -d '{"durable":true}' \
    "${BASE_URL}/queues/${VHOST}/audit.service.storage.dlq"

# Bind DLQ to DLX
echo "🔗 Binding DLQ to DLX"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X POST \
    -H "content-type:application/json" \
    -d '{"routing_key":"#"}' \
    "${BASE_URL}/bindings/${VHOST}/e/audit.events.failed/q/audit.service.storage.dlq"

# Declare Main Exchange
echo "📮 Creating Main Exchange: audit.events"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X PUT \
    -H "content-type:application/json" \
    -d '{"type":"topic","durable":true}' \
    "${BASE_URL}/exchanges/${VHOST}/audit.events"

# Declare Main Queue with DLX configuration
echo "📮 Creating Main Queue: audit.service.storage"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X PUT \
    -H "content-type:application/json" \
    -d '{
        "durable":true,
        "arguments":{
            "x-dead-letter-exchange":"audit.events.failed",
            "x-message-ttl":86400000
        }
    }' \
    "${BASE_URL}/queues/${VHOST}/audit.service.storage"

# Bind Main Queue to Main Exchange
echo "🔗 Binding Main Queue to Main Exchange"
curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASS}" \
    -X POST \
    -H "content-type:application/json" \
    -d '{"routing_key":"audit.#"}' \
    "${BASE_URL}/bindings/${VHOST}/e/audit.events/q/audit.service.storage"

echo ""
echo "✅ RabbitMQ topology setup complete!"
echo ""
echo "📊 Summary:"
echo "   - Exchange: audit.events (topic)"
echo "   - Queue: audit.service.storage (with DLX)"
echo "   - DLX: audit.events.failed (topic)"
echo "   - DLQ: audit.service.storage.dlq"
echo "   - Routing Key: audit.#"
echo ""
echo "🌐 Access RabbitMQ Management UI at: http://${RABBITMQ_HOST}:${RABBITMQ_PORT}"
echo "   Username: ${RABBITMQ_USER}"
echo "   Password: ${RABBITMQ_PASS}"
