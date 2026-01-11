#!/bin/bash

# Integration test script for the audit logging system

set -e

echo "🧪 Audit Log System - Integration Test"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if services are running
echo "1️⃣  Checking if services are running..."

if ! curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${RED}❌ API service is not running${NC}"
    echo "   Run: make run-api"
    exit 1
fi
echo -e "${GREEN}✅ API service is running${NC}"

if ! curl -s http://localhost:8080/ready > /dev/null; then
    echo -e "${YELLOW}⚠️  Dependencies not ready (RabbitMQ or immudb might be down)${NC}"
else
    echo -e "${GREEN}✅ All dependencies are ready${NC}"
fi

echo ""
echo "2️⃣  Generating JWT token..."
JWT_TOKEN=$(go run scripts/test/generate_jwt.go | grep "Token:" | awk '{print $2}')
if [ -z "$JWT_TOKEN" ]; then
    echo -e "${RED}❌ Failed to generate JWT token${NC}"
    exit 1
fi
echo -e "${GREEN}✅ JWT token generated${NC}"

echo ""
echo "3️⃣  Publishing test messages to RabbitMQ..."
if command -v python3 &> /dev/null; then
    python3 scripts/test/publish_test_logs.py
    echo -e "${GREEN}✅ Test messages published${NC}"
else
    echo -e "${YELLOW}⚠️  Python3 not found, skipping message publishing${NC}"
    echo "   Install Python3 and pika: pip3 install pika"
fi

echo ""
echo "4️⃣  Waiting for messages to be processed (5 seconds)..."
sleep 5

echo ""
echo "5️⃣  Testing API endpoints..."

# Test search endpoint
echo ""
echo "📍 Testing search endpoint..."
SEARCH_RESPONSE=$(curl -s -H "Authorization: Bearer $JWT_TOKEN" \
    "http://localhost:8080/api/v1/logs?service_origin=payment-service&limit=5")

if echo "$SEARCH_RESPONSE" | grep -q "logs"; then
    COUNT=$(echo "$SEARCH_RESPONSE" | grep -o '"count":[0-9]*' | grep -o '[0-9]*')
    echo -e "${GREEN}✅ Search endpoint working - Found $COUNT logs${NC}"
else
    echo -e "${RED}❌ Search endpoint failed${NC}"
    echo "Response: $SEARCH_RESPONSE"
fi

# Test without auth (should fail)
echo ""
echo "📍 Testing authentication (should fail without token)..."
UNAUTH_RESPONSE=$(curl -s -w "\n%{http_code}" \
    "http://localhost:8080/api/v1/logs?service_origin=payment-service")
HTTP_CODE=$(echo "$UNAUTH_RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ]; then
    echo -e "${GREEN}✅ Authentication working - Unauthorized request blocked${NC}"
else
    echo -e "${RED}❌ Authentication not working - Expected 401, got $HTTP_CODE${NC}"
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}✅ Integration tests completed!${NC}"
echo ""
echo "📊 Next steps:"
echo "  1. Check RabbitMQ UI: http://localhost:15672 (admin/admin123)"
echo "  2. View consumer logs for batch processing details"
echo "  3. Query logs using the API with the generated JWT token"
echo ""
