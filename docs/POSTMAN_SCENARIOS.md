# Postman Test Scenarios for Audit Log System

This guide provides a set of manual test scenarios you can perform using Postman to verify the Audit Log System.

## 🛠️ Prerequisites

1. **Start the System**:
   ```bash
   make setup
   make run-api
   # (Optional) make run-consumer if you want to test end-to-end flow
   ```

2. **Generate a JWT Token**:
   Run the following command in your terminal to get a valid token:
   ```bash
   make generate-jwt
   ```
   *Copy the token string for use in Postman.*

## ⚙️ Postman Setup

1. **Create a New Collection**: Name it "Audit Log System".
2. **Set Variables** (Collection Level):
   - `baseUrl`: `http://localhost:8080`
   - `token`: `<PASTE_YOUR_JWT_TOKEN_HERE>`
3. **Configure Authorization** (Collection Level):
   - **Type**: Bearer Token
   - **Token**: `{{token}}`

---

## 🧪 Test Scenarios

### 1. Health Checks (No Auth Required)

Verify the system is running and dependencies are connected.

#### **Scenario 1.1: System Liveness**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/health`
- **Auth**: Inherit from parent (or None)
- **Expected Status**: `200 OK`
- **Expected Body**:
  ```json
  {
    "status": "up",
    "timestamp": "..."
  }
  ```

#### **Scenario 1.2: System Readiness**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/ready`
- **Expected Status**: `200 OK` (if RabbitMQ and immudb are up)
- **Expected Body**:
  ```json
  {
    "status": "up",
    "components": {
      "immudb": "up",
      "rabbitmq": "up"
    }
  }
  ```

---

### 2. Search Logs (Requires Auth)

Query the audit logs stored in immudb.

#### **Scenario 2.1: Search by Service Origin**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/api/v1/logs?service_origin=payment-service`
- **Expected Status**: `200 OK`
- **Expected Body**: A list of log entries.
  ```json
  {
    "logs": [ ... ],
    "count": 10,
    "total": 100
  }
  ```

#### **Scenario 2.2: Search with Time Range**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/api/v1/logs?service_origin=payment-service&start_time=2026-01-01T00:00:00Z`
- **Expected Status**: `200 OK`

#### **Scenario 2.3: Search with Limit**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/api/v1/logs?service_origin=payment-service&limit=5`
- **Expected Status**: `200 OK`
- **Verification**: Ensure only 5 items are returned.

---

### 3. Cryptographic Verification (Requires Auth)

Verify that a log entry has not been tampered with.

#### **Scenario 3.1: Verify a Log Entry**
1. **Prerequisite**: Perform a search (Scenario 2.1) and copy a `key` from one of the logs (e.g., `payment-service:2026-01-11T...:uuid`).
2. **Request**:
   - **Method**: `POST`
   - **URL**: `{{baseUrl}}/api/v1/verify`
   - **Body** (JSON):
     ```json
     {
       "key": "<PASTE_THE_KEY_HERE>"
     }
     ```
3. **Expected Status**: `200 OK`
4. **Expected Body**:
   ```json
   {
     "verified": true,
     "tx_id": 12345,
     "message": "Cryptographic proof verified successfully"
   }
   ```

---

### 4. Error Handling

Verify the system handles bad requests correctly.

#### **Scenario 4.1: Unauthorized Access**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/api/v1/logs?service_origin=test`
- **Auth**: **No Auth** (Override collection default)
- **Expected Status**: `401 Unauthorized`

#### **Scenario 4.2: Missing Required Parameter**
- **Method**: `GET`
- **URL**: `{{baseUrl}}/api/v1/logs` (No `service_origin`)
- **Expected Status**: `400 Bad Request`
- **Expected Body**:
  ```json
  {
    "error": "service_origin is required"
  }
  ```

#### **Scenario 4.3: Verify Non-Existent Key**
- **Method**: `POST`
- **URL**: `{{baseUrl}}/api/v1/verify`
- **Body**:
  ```json
  {
    "key": "non-existent-key"
  }
  ```
- **Expected Status**: `404 Not Found`
