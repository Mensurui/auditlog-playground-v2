#!/usr/bin/env python3
"""
Test script to publish audit log messages to RabbitMQ
"""

import pika
import json
import uuid
from datetime import datetime
import sys

def publish_audit_log(service_origin, log_level, payload, count=1):
    """Publish audit log messages to RabbitMQ"""
    
    # Connect to RabbitMQ
    connection = pika.BlockingConnection(
        pika.URLParameters('amqp://admin:admin123@localhost:5672/')
    )
    channel = connection.channel()
    
    print(f"📤 Publishing {count} audit log(s) to RabbitMQ...")
    
    for i in range(count):
        audit_log = {
            "id": str(uuid.uuid4()),
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "service_origin": service_origin,
            "log_level": log_level,
            "payload": payload
        }
        
        channel.basic_publish(
            exchange='audit.events',
            routing_key=f'audit.{service_origin}',
            body=json.dumps(audit_log)
        )
        
        print(f"  ✅ Published log {i+1}/{count}: ID={audit_log['id']}")
    
    connection.close()
    print(f"✅ Successfully published {count} message(s)")

if __name__ == "__main__":
    # Example 1: Payment service log
    print("\n=== Example 1: Payment Service ===")
    publish_audit_log(
        service_origin="payment-service",
        log_level="INFO",
        payload={
            "action": "payment_processed",
            "user_id": "user-123",
            "amount": 99.99,
            "currency": "USD",
            "transaction_id": "txn-" + str(uuid.uuid4())
        },
        count=5
    )
    
    # Example 2: Auth service log
    print("\n=== Example 2: Auth Service ===")
    publish_audit_log(
        service_origin="auth-service",
        log_level="WARNING",
        payload={
            "action": "failed_login_attempt",
            "user_id": "user-456",
            "ip_address": "192.168.1.100",
            "reason": "invalid_password"
        },
        count=3
    )
    
    # Example 3: Inventory service log
    print("\n=== Example 3: Inventory Service ===")
    publish_audit_log(
        service_origin="inventory-service",
        log_level="INFO",
        payload={
            "action": "stock_updated",
            "product_id": "prod-789",
            "old_quantity": 100,
            "new_quantity": 95,
            "updated_by": "user-123"
        },
        count=2
    )
    
    # Example 4: Invalid log (missing service_origin) - should go to DLQ
    print("\n=== Example 4: Invalid Log (will go to DLQ) ===")
    connection = pika.BlockingConnection(
        pika.URLParameters('amqp://admin:admin123@localhost:5672/')
    )
    channel = connection.channel()
    
    invalid_log = {
        "id": str(uuid.uuid4()),
        "timestamp": datetime.utcnow().isoformat() + "Z",
        # Missing service_origin - should be rejected
        "log_level": "ERROR",
        "payload": {"error": "This should go to DLQ"}
    }
    
    channel.basic_publish(
        exchange='audit.events',
        routing_key='audit.invalid',
        body=json.dumps(invalid_log)
    )
    print(f"  ✅ Published invalid log (should go to DLQ)")
    connection.close()
    
    print("\n✅ All test messages published!")
    print("\n📊 Summary:")
    print("  - Payment service: 5 logs")
    print("  - Auth service: 3 logs")
    print("  - Inventory service: 2 logs")
    print("  - Invalid log: 1 log (will go to DLQ)")
    print("\n💡 Check the consumer logs to see processing")
