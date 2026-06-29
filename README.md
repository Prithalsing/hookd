# Hookd 🪝

An efficient, concurrent webhook dispatcher and event delivery service built in Go and backed by PostgreSQL.

---

## 🚀 Features

- **Webhook Registration**: Register endpoints to subscribe to specific event types.
- **Asynchronous Ingestion**: Receive incoming events and route them to subscribers instantly.
- **Concurrent Worker Pools**: High-performance background workers utilizing Go channels to handle high-throughput delivery.
- **Robust Delivery Logs**: Complete tracking of every delivery attempt (status, response codes, error logs).
- **Dead-Letter Storage**: Permanently failing webhook deliveries are archived in a Dead-Letter table for debugging.
- **Resilient Transport Settings**: Connection-pooling and tuned `http.Client` parameters to prevent socket/port exhaustion.

---

## 📁 Project Structure

```text
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go       # Entry point; sets up worker pools & HTTP server
│   ├── internal/
│   │   ├── api/              # HTTP Route Handlers
│   │   ├── models/           # Data definitions (Webhook, Job, Attempt)
│   │   ├── store/            # PostgreSQL operations (using pgxpool)
│   │   └── worker/           # Concurrency-safe HTTP POST worker execution
│   ├── init.sql              # Database schema migrations
│   └── go.mod                # Go modules definition
├── docker-compose.yml        # PostgreSQL service definition
└── README.md                 # Project documentation
```

---

## 🛠️ Database Schema

The system uses three tables to manage webhooks and delivery status:

1. **`webhooks`**: Stores registered target URLs and subscribed event types.
2. **`delivery_attempts`**: Logs each webhook request, HTTP response code, and error messages.
3. **`dead_letters`**: Archives failed jobs that exceeded maximum retries.

---

## 🏃 Running Locally

### 1. Run the database
Start the PostgreSQL container:
```bash
docker-compose up -d
```

The database initializes with the tables defined in `backend/init.sql`.

### 2. Start the Go server
Navigate to the backend directory and run the main entry point:
```bash
cd backend
go run cmd/server/main.go
```

The server will start on port `:8000`.

---

## 🔌 API Documentation

### 1. Health Check
Checks the server status.
* **URL**: `/health`
* **Method**: `GET`

### 2. Register Webhook
Register a target URL to subscribe to specific events.
* **URL**: `/webhooks/register`
* **Method**: `POST`
* **Payload**:
  ```json
  {
    "url": "http://your-server.com/callback",
    "event_type": "user.created"
  }
  ```

### 3. Ingest Event
Triggers dispatching of an event to all subscribers of that event type.
* **URL**: `/events`
* **Method**: `POST`
* **Payload**:
  ```json
  {
    "event_type": "user.created",
    "payload": "{\"user_id\": 42, \"name\": \"Alice\"}"
  }
  ```
