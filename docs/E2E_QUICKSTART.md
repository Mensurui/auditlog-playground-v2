# Quick Start: E2E Testing Guide

## 🚀 Quick Setup (5 minutes)

### Step 1: Start Infrastructure
```bash
cd /home/mensur/Desktop/auditlog
make setup
```

**Expected output**:
```
🐳 Starting Docker containers...
✅ Infrastructure setup complete!
```

**Verify**:
- RabbitMQ UI: http://localhost:15672 (admin/admin123)
- immudb running on port 3322

### Step 2: Build Services
```bash
make build
```

**Expected output**:
```
🔨 Building consumer...
🔨 Building API...
```

**Verify**:
```bash
ls -la bin/
# Should show: consumer and api binaries
```

### Step 3: Start Consumer (Terminal 1)
```bash
make run-consumer
```

**Expected output**:
```
🚀 Starting Audit Log Consumer Service
✅ Connected to immudb
✅ Connected to RabbitMQ
✅ Consumer service started successfully
```

### Step 4: Start API (Terminal 2)
```bash
make run-api
```

**Expected output**:
```
🚀 Starting Audit Log API Service
✅ Connected to immudb
✅ API service started successfully
```

### Step 5: Run E2E Tests (Terminal 3)
```bash
make test-e2e
```

---

## 📋 E2E Test Checklist

Before running tests, ensure:

- [ ] Docker is running
- [ ] Infrastructure is up (`docker ps` shows immudb and rabbitmq)
- [ ] Consumer service is running
- [ ] API service is running
- [ ] Port 8080 is accessible (`curl http://localhost:8080/health`)

---

## 🧪 Test Suites Overview

The E2E test runs **10 test suites** with **~45 tests total**:

| Suite | Tests | Description |
|-------|-------|-------------|
| 1. Infrastructure | 9 | Docker, containers, ports |
| 2. RabbitMQ Topology | 5 | Exchanges, queues, DLX |
| 3. API Service | 5 | Health, ready endpoints |
| 4. Authentication | 4 | JWT generation, validation |
| 5. Message Publishing | 3 | Publish, consume, DLQ |
| 6. Consumer Service | 3 | Binary, process checks |
| 7. API Endpoints | 5 | Search, verify endpoints |
| 8. Data Integrity | 2 | End-to-end data flow |
| 9. Error Handling | 5 | Invalid requests |
| 10. Performance | 3 | Latency, load testing |

---

## 📊 Expected Test Results

### ✅ All Tests Passing (100%)

```
📊 TEST SUMMARY
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Total Tests:  45
Passed:       45
Failed:       0

Success Rate: 100%

✅ E2E Tests PASSED!
```

### ⚠️ Partial Pass (90%+)

Some optional tests may be skipped if dependencies are missing:
- Message publishing tests (requires Python + pika)
- Load tests (requires Apache Bench)

This is still considered a PASS.

### ❌ Failures

If tests fail, check:

1. **Infrastructure not running**:
   ```bash
   docker ps
   make setup
   ```

2. **Services not started**:
   ```bash
   # Check if running
   curl http://localhost:8080/health
   
   # Restart if needed
   make run-consumer
   make run-api
   ```

3. **Port conflicts**:
   ```bash
   # Check what's using ports
   lsof -i :8080
   lsof -i :5672
   lsof -i :3322
   ```

---

## 🔍 Individual Test Commands

### Test Infrastructure
```bash
# Check Docker
docker ps

# Check immudb
nc -z localhost 3322 && echo "✅ immudb accessible"

# Check RabbitMQ
nc -z localhost 5672 && echo "✅ RabbitMQ accessible"
```

### Test API
```bash
# Health check
curl http://localhost:8080/health

# Ready check
curl http://localhost:8080/ready

# Generate JWT
make generate-jwt
```

### Test Message Flow
```bash
# Publish test messages
make publish-test-logs

# Check queue
curl -u admin:admin123 http://localhost:15672/api/queues/%2F/audit.service.storage
```

### Test Search API
```bash
# Generate token
TOKEN=$(make generate-jwt 2>/dev/null | grep "Token:" | awk '{print $2}')

# Search logs
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/logs?service_origin=payment-service&limit=10"
```

---

## 🐛 Troubleshooting

### Problem: "Connection refused" errors

**Cause**: Services not running

**Fix**:
```bash
# Check what's running
ps aux | grep -E "consumer|api"

# Start services
make run-consumer  # Terminal 1
make run-api       # Terminal 2
```

### Problem: "Docker containers not found"

**Cause**: Infrastructure not started

**Fix**:
```bash
make setup
```

### Problem: "Python tests skipped"

**Cause**: Python or pika not installed

**Fix**:
```bash
# Install Python 3
sudo apt-get install python3 python3-pip

# Install pika
pip3 install pika
```

### Problem: "JWT generation failed"

**Cause**: Go dependencies not installed

**Fix**:
```bash
go mod tidy
go mod download
```

### Problem: "RabbitMQ topology not found"

**Cause**: Topology script not run

**Fix**:
```bash
./scripts/rabbitmq-setup.sh
```

---

## 📈 Performance Expectations

### API Response Times
- Health endpoint: <50ms
- Search endpoint: <200ms
- Verify endpoint: <300ms

### Message Processing
- Batch size: 50 messages
- Batch timeout: 100ms
- Throughput: ~10,000 messages/second

### Resource Usage
- Consumer: ~50MB RAM
- API: ~30MB RAM
- immudb: ~100MB RAM
- RabbitMQ: ~150MB RAM

---

## 🎯 Success Criteria

| Metric | Target | Critical |
|--------|--------|----------|
| Test pass rate | ≥90% | Yes |
| API availability | 100% | Yes |
| Message loss | 0% | Yes |
| Response time (p95) | <500ms | No |
| Error rate | <1% | Yes |

---

## 📝 Test Logs

### View Consumer Logs
```bash
# If running with make run-consumer
# Logs appear in Terminal 1

# If running as binary
./bin/consumer 2>&1 | tee consumer.log
```

### View API Logs
```bash
# If running with make run-api
# Logs appear in Terminal 2

# If running as binary
./bin/api 2>&1 | tee api.log
```

### View Docker Logs
```bash
# RabbitMQ
make logs-rabbitmq

# immudb
make logs-immudb
```

---

## 🔄 Continuous Testing

### Watch Mode (Auto-rerun on changes)
```bash
# Install entr
sudo apt-get install entr

# Watch Go files and rerun tests
find . -name "*.go" | entr -c make test-e2e
```

### Scheduled Testing
```bash
# Add to crontab for hourly tests
0 * * * * cd /home/mensur/Desktop/auditlog && make test-e2e >> /var/log/audit-e2e.log 2>&1
```

---

## 📚 Additional Resources

- **Full Test Documentation**: [docs/E2E_TESTING.md](../docs/E2E_TESTING.md)
- **API Documentation**: [README.md](../README.md#api-documentation)
- **Architecture**: [walkthrough.md](/.gemini/antigravity/brain/41eb2a2d-e6f3-4848-9c41-b5a4d9f46594/walkthrough.md)

---

## ✅ Quick Validation

Run this one-liner to validate everything:

```bash
make setup && \
  make build && \
  (make run-consumer &) && \
  (make run-api &) && \
  sleep 5 && \
  make test-e2e
```

**Expected**: All tests pass with 90%+ success rate

---

## 🎓 Next Steps After E2E Tests Pass

1. **Publish Real Messages**: Integrate with your services
2. **Monitor Performance**: Set up Grafana dashboards
3. **Production Deployment**: Use Kubernetes manifests
4. **Security Hardening**: Change default passwords, enable TLS
5. **Scaling**: Add more consumer instances

---

## 💡 Pro Tips

1. **Run tests in CI/CD**: Add to GitHub Actions/GitLab CI
2. **Test before commits**: Use pre-commit hooks
3. **Monitor test duration**: Track regression in test speed
4. **Keep tests updated**: Update when adding features
5. **Document failures**: Create issues for flaky tests

---

## 🆘 Getting Help

If E2E tests fail and you can't resolve:

1. Check the test output for specific failures
2. Review the troubleshooting section
3. Check service logs
4. Verify infrastructure is healthy
5. Try restarting everything: `make clean-infra && make setup`

**Still stuck?** Check the full documentation in `docs/E2E_TESTING.md`
