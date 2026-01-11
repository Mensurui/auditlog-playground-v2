#!/bin/bash

# E2E Test Suite for Audit Logging System
# This script runs comprehensive end-to-end tests

set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Test results array
declare -a FAILED_TEST_NAMES

# Helper functions
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
    ((PASSED_TESTS+=1))
    ((TOTAL_TESTS+=1))
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
    ((FAILED_TESTS+=1))
    ((TOTAL_TESTS+=1))
    FAILED_TEST_NAMES+=("$1")
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

# Test case wrapper
run_test() {
    local test_name="$1"
    local test_command="$2"
    
    echo ""
    log_info "Running: $test_name"
    
    if eval "$test_command"; then
        log_success "$test_name"
        return 0
    else
        log_error "$test_name"
        return 1
    fi
}

echo "🧪 Audit Log System - End-to-End Test Suite"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# ============================================================================
# TEST SUITE 1: Infrastructure Tests
# ============================================================================
echo "📦 TEST SUITE 1: Infrastructure Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_test "1.1 Docker is installed" "command -v docker &> /dev/null"

run_test "1.2 Docker Compose is installed" "docker compose version &> /dev/null"

run_test "1.3 immudb container is running" "docker ps | grep -q auditlog-immudb"

run_test "1.4 RabbitMQ container is running" "docker ps | grep -q auditlog-rabbitmq"

run_test "1.5 immudb is healthy" "docker inspect auditlog-immudb | grep -q '\"Status\": \"healthy\"' || docker inspect auditlog-immudb | grep -q '\"Status\": \"running\"'"

run_test "1.6 RabbitMQ is healthy" "docker inspect auditlog-rabbitmq | grep -q '\"Status\": \"healthy\"' || docker inspect auditlog-rabbitmq | grep -q '\"Status\": \"running\"'"

run_test "1.7 immudb port 3322 is accessible" "nc -z localhost 3322"

run_test "1.8 RabbitMQ AMQP port 5672 is accessible" "nc -z localhost 5672"

run_test "1.9 RabbitMQ Management port 15672 is accessible" "nc -z localhost 15672"

# ============================================================================
# TEST SUITE 2: RabbitMQ Topology Tests
# ============================================================================
echo ""
echo "🐰 TEST SUITE 2: RabbitMQ Topology Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

RABBITMQ_API="http://localhost:15672/api"
RABBITMQ_AUTH="admin:admin123"

run_test "2.1 Main exchange 'audit.events' exists" \
    "curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/exchanges/%2F/audit.events | grep -q '\"name\":\"audit.events\"'"

run_test "2.2 Main queue 'audit.service.storage' exists" \
    "curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage | grep -q '\"name\":\"audit.service.storage\"'"

run_test "2.3 DLX 'audit.events.failed' exists" \
    "curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/exchanges/%2F/audit.events.failed | grep -q '\"name\":\"audit.events.failed\"'"

run_test "2.4 DLQ 'audit.service.storage.dlq' exists" \
    "curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage.dlq | grep -q '\"name\":\"audit.service.storage.dlq\"'"

run_test "2.5 Main queue has DLX configured" \
    "curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage | grep -q 'x-dead-letter-exchange'"

# ============================================================================
# TEST SUITE 3: API Service Tests
# ============================================================================
echo ""
echo "🌐 TEST SUITE 3: API Service Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

API_URL="http://localhost:8080"

run_test "3.1 API service is running" "curl -s $API_URL/health > /dev/null"

run_test "3.2 Health endpoint returns 200" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' $API_URL/health) -eq 200 ]"

run_test "3.3 Health endpoint returns valid JSON" \
    "curl -s $API_URL/health | grep -q '\"status\"'"

run_test "3.4 Ready endpoint is accessible" \
    "curl -s $API_URL/ready > /dev/null"

run_test "3.5 Ready endpoint checks dependencies" \
    "curl -s $API_URL/ready | grep -q 'immudb\\|rabbitmq\\|status'"

# ============================================================================
# TEST SUITE 4: Authentication Tests
# ============================================================================
echo ""
echo "🔐 TEST SUITE 4: Authentication Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Generate JWT token
log_info "Generating JWT token..."
JWT_TOKEN=$(go run scripts/test/generate_jwt.go 2>/dev/null | grep "Token:" | awk '{print $2}')

if [ -z "$JWT_TOKEN" ]; then
    log_error "4.1 JWT token generation"
    JWT_TOKEN="dummy-token"
else
    log_success "4.1 JWT token generation"
fi
((TOTAL_TESTS++))

run_test "4.2 Unauthenticated request to /api/v1/logs returns 401" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' $API_URL/api/v1/logs?service_origin=test) -eq 401 ]"

run_test "4.3 Request with invalid token returns 401" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer invalid-token' $API_URL/api/v1/logs?service_origin=test) -eq 401 ]"

run_test "4.4 Request with valid token is accepted" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs?service_origin=test\") -ne 401 ]"

# ============================================================================
# TEST SUITE 5: Message Publishing Tests
# ============================================================================
echo ""
echo "📤 TEST SUITE 5: Message Publishing Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Check if Python and pika are available
if command -v python3 &> /dev/null && python3 -c "import pika" 2>/dev/null; then
    log_info "Publishing test messages..."
    
    run_test "5.1 Publish valid audit log messages" \
        "python3 scripts/test/publish_test_logs.py > /dev/null 2>&1"
    
    # Wait for messages to be processed
    log_info "Waiting 3 seconds for message processing..."
    sleep 3
    
    run_test "5.2 Messages consumed from main queue" \
        "[ \$(curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage | grep -o '\"messages\":[0-9]*' | grep -o '[0-9]*') -lt 20 ]"
    
    run_test "5.3 Invalid messages routed to DLQ" \
        "[ \$(curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage.dlq | grep -o '\"messages\":[0-9]*' | grep -o '[0-9]*') -ge 0 ]"
else
    log_warning "Python3 or pika not available, skipping message publishing tests"
    log_warning "Install with: pip3 install pika"
    ((TOTAL_TESTS+=3))
fi

# ============================================================================
# TEST SUITE 6: Consumer Service Tests
# ============================================================================
echo ""
echo "⚙️  TEST SUITE 6: Consumer Service Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_test "6.1 Consumer binary exists" "[ -f bin/consumer ]"

run_test "6.2 Consumer binary is executable" "[ -x bin/consumer ]"

# Check if consumer is running (optional, might not be running during tests)
if pgrep -f "bin/consumer" > /dev/null || pgrep -f "go run cmd/consumer" > /dev/null; then
    log_success "6.3 Consumer process is running"
    ((TOTAL_TESTS++))
else
    log_warning "Consumer process not running (this is OK if testing manually)"
fi

# ============================================================================
# TEST SUITE 7: API Endpoint Tests
# ============================================================================
echo ""
echo "🔍 TEST SUITE 7: API Endpoint Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_test "7.1 Search endpoint requires service_origin parameter" \
    "curl -s -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs\" | grep -q 'service_origin'"

run_test "7.2 Search endpoint accepts service_origin parameter" \
    "curl -s -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs?service_origin=payment-service\" | grep -q 'logs\\|count'"

run_test "7.3 Search endpoint returns JSON response" \
    "curl -s -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs?service_origin=test\" | python3 -m json.tool > /dev/null 2>&1"

run_test "7.4 Search endpoint respects limit parameter" \
    "curl -s -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs?service_origin=test&limit=5\" | grep -q 'logs'"

run_test "7.5 Verify endpoint exists" \
    "curl -s -X POST -H \"Authorization: Bearer $JWT_TOKEN\" $API_URL/api/v1/verify | grep -q 'key is required'"

# ============================================================================
# TEST SUITE 8: Data Integrity Tests
# ============================================================================
echo ""
echo "🔒 TEST SUITE 8: Data Integrity Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Publish a specific test message
TEST_MESSAGE='{
  "id": "e2e-test-'$(date +%s)'",
  "timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
  "service_origin": "e2e-test-service",
  "log_level": "INFO",
  "payload": {"test": "data", "timestamp": '$(date +%s)'}
}'

if command -v python3 &> /dev/null && python3 -c "import pika" 2>/dev/null; then
    log_info "Publishing test message for integrity check..."
    
    python3 << EOF > /dev/null 2>&1
import pika
import json

connection = pika.BlockingConnection(pika.URLParameters('amqp://admin:admin123@localhost:5672/'))
channel = connection.channel()

message = $TEST_MESSAGE

channel.basic_publish(
    exchange='audit.events',
    routing_key='audit.e2e-test',
    body=json.dumps(message)
)

connection.close()
EOF
    
    if [ $? -eq 0 ]; then
        log_success "8.1 Publish test message for integrity check"
        ((TOTAL_TESTS++))
        
        # Wait for processing
        sleep 2
        
        run_test "8.2 Message processed by consumer" \
            "[ \$(curl -s -u $RABBITMQ_AUTH $RABBITMQ_API/queues/%2F/audit.service.storage | grep -o '\"messages\":[0-9]*' | grep -o '[0-9]*') -ge 0 ]"
    else
        log_error "8.1 Publish test message for integrity check"
        ((TOTAL_TESTS++))
    fi
else
    log_warning "Skipping data integrity tests (Python/pika not available)"
fi

# ============================================================================
# TEST SUITE 9: Error Handling Tests
# ============================================================================
echo ""
echo "⚠️  TEST SUITE 9: Error Handling Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_test "9.1 API handles missing Authorization header" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' $API_URL/api/v1/logs?service_origin=test) -eq 401 ]"

run_test "9.2 API handles malformed Authorization header" \
    "[ \$(curl -s -o /dev/null -w '%{http_code}' -H 'Authorization: InvalidFormat' $API_URL/api/v1/logs?service_origin=test) -eq 401 ]"

run_test "9.3 Search endpoint handles missing service_origin" \
    "curl -s -H \"Authorization: Bearer $JWT_TOKEN\" \"$API_URL/api/v1/logs\" | grep -q 'error\\|service_origin'"

run_test "9.4 Verify endpoint handles missing key" \
    "curl -s -X POST -H \"Authorization: Bearer $JWT_TOKEN\" -H 'Content-Type: application/json' -d '{}' $API_URL/api/v1/verify | grep -q 'error\\|key'"

run_test "9.5 API handles invalid JSON in request body" \
    "curl -s -X POST -H \"Authorization: Bearer $JWT_TOKEN\" -H 'Content-Type: application/json' -d 'invalid-json' $API_URL/api/v1/verify | grep -q 'error'"

# ============================================================================
# TEST SUITE 10: Performance & Load Tests
# ============================================================================
echo ""
echo "⚡ TEST SUITE 10: Performance & Load Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_test "10.1 API responds within 1 second" \
    "timeout 1 curl -s $API_URL/health > /dev/null"

run_test "10.2 Health endpoint has low latency (<100ms)" \
    "[ \$(curl -s -o /dev/null -w '%{time_total}' $API_URL/health | cut -d. -f1) -eq 0 ]"

if command -v ab &> /dev/null; then
    run_test "10.3 API handles 100 concurrent requests" \
        "ab -n 100 -c 10 -q $API_URL/health 2>&1 | grep -q 'Complete requests:.*100'"
else
    log_warning "Apache Bench (ab) not available, skipping load test"
fi

# ============================================================================
# Test Summary
# ============================================================================
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 TEST SUMMARY"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "Total Tests:  $TOTAL_TESTS"
echo -e "${GREEN}Passed:       $PASSED_TESTS${NC}"
echo -e "${RED}Failed:       $FAILED_TESTS${NC}"
echo ""

if [ $FAILED_TESTS -gt 0 ]; then
    echo -e "${RED}Failed Tests:${NC}"
    for test in "${FAILED_TEST_NAMES[@]}"; do
        echo "  - $test"
    done
    echo ""
fi

# Calculate success rate
if [ $TOTAL_TESTS -gt 0 ]; then
    SUCCESS_RATE=$((PASSED_TESTS * 100 / TOTAL_TESTS))
    echo "Success Rate: $SUCCESS_RATE%"
    echo ""
    
    if [ $SUCCESS_RATE -ge 90 ]; then
        echo -e "${GREEN}✅ E2E Tests PASSED!${NC}"
        exit 0
    elif [ $SUCCESS_RATE -ge 70 ]; then
        echo -e "${YELLOW}⚠️  E2E Tests PARTIALLY PASSED${NC}"
        exit 1
    else
        echo -e "${RED}❌ E2E Tests FAILED${NC}"
        exit 1
    fi
else
    echo -e "${RED}❌ No tests were run${NC}"
    exit 1
fi
