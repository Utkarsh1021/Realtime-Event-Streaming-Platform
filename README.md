# Real-Time Event Streaming & Analytics Platform

A high-throughput, industry-grade distributed event ingestion and analytics platform built with Golang, Apache Kafka, PostgreSQL, Docker, Prometheus, and Grafana.

---

## Architecture Overview

```mermaid
flowchart TD
    Client[Client / REST API] -->|POST /events| Producer[Producer Service]
    
    subgraph Service Layer
        Producer -->|Publish| Kafka[Apache Kafka: event-stream]
        Kafka -->|Poll Channel| Consumer[Consumer Service]
    end

    subgraph Data & Concurrency Layer
        Consumer -->|Worker Pool| Worker1[Worker 1]
        Consumer -->|Worker Pool| Worker2[Worker 2]
        Consumer -->|Worker Pool| WorkerN[Worker N]
        Worker1 -->|Insert with Exponential Backoff| DB[(PostgreSQL)]
        Worker2 -->|Insert with Exponential Backoff| DB
        WorkerN -->|Insert with Exponential Backoff| DB
    end

    subgraph Analytics Layer
        DB -->|Aggregate Queries| Analytics[Analytics Service]
        Analytics -->|GET /analytics/*| AnalyticsClient[Dashboard / User]
    end

    subgraph Monitoring Layer
        Prometheus[Prometheus Server] -->|Scrape /metrics| Producer
        Prometheus -->|Scrape /metrics| Consumer
        Prometheus -->|Scrape /metrics| Analytics
        Grafana[Grafana Dashboard] -->|Query| Prometheus
    end
```

### Component Details

1. **Producer Service**: High-performance HTTP server built using Gin that validates events, assigns a unique `X-Request-ID` for tracing, and streams payloads to Kafka.
2. **Kafka Broker**: Messages are stored in a distributed topic called `event-stream` with 3 partitions to scale throughput.
3. **Consumer Service**: A multi-worker background daemon. It consumes messages from Kafka, parses them, handles PostgreSQL inserts with an exponential backoff retry mechanism (resolving DB write contentions), and manually commits offsets once successful.
4. **Analytics Service**: A read-heavy HTTP service querying aggregated stats (unique active users, event counts, event types, and financial transaction totals).
5. **Monitoring (Prometheus & Grafana)**: Standard prometheus client registers custom gauges/counters in each service. Grafana is preloaded with configurations to load a custom dashboard displaying API throughput, broker lag/ops, database insertion success/fail ratios, and average latency.

---

## Tech Stack
* **Language**: Go 1.24+
* **Framework**: Gin Gonic
* **Message Queue**: Apache Kafka (Confluent Platform)
* **Database**: PostgreSQL 15
* **Monitoring**: Prometheus & Grafana
* **Deployment**: Docker & Docker Compose

---

## Getting Started

### Prerequisites
* Docker and Docker Compose installed.
* `curl` or `Postman` (for testing API endpoints).

### Setup & Launch

1. Clone or navigate to the project directory.
2. Spin up all infrastructure and service containers:
   ```bash
   make up
   ```
   *(Alternatively, run `docker compose up --build -d`)*
   
3. Check the startup status to ensure all components are healthy:
   ```bash
   make status
   ```

---

## API Documentation

### 1. Event Ingestion (Producer)
* **Endpoint**: `POST http://localhost:18080/events`
* **Content-Type**: `application/json`
* **Headers**: `X-Request-ID` (Optional, generated if missing)
* **Sample Request**:
  ```json
  {
    "user_id": "usr_772",
    "event_type": "payment_success",
    "amount": 500.00
  }
  ```
* **Response (202 Accepted)**:
  ```json
  {
    "message": "Event received and queued",
    "event_type": "payment_success",
    "user_id": "usr_772"
  }
  ```

---

### 2. Stats & Aggregations (Analytics)

* **GET /analytics/events**
  * **Endpoint**: `http://localhost:18082/analytics/events`
  * **Response (200 OK)**:
    ```json
    {
      "total_events": 140,
      "breakdown": {
        "page_view": 90,
        "payment_success": 50
      }
    }
    ```

* **GET /analytics/payments**
  * **Endpoint**: `http://localhost:18082/analytics/payments`
  * **Response (200 OK)**:
    ```json
    {
      "total_payments": 25000.00,
      "payment_count": 50
    }
    ```

* **GET /analytics/users**
  * **Endpoint**: `http://localhost:18082/analytics/users`
  * **Response (200 OK)**:
    ```json
    {
      "active_users": 12
    }
    ```

---

### 3. Monitoring & Dashboards

* **Metrics Route**: `/metrics` (available on `localhost:18080` (Producer), `localhost:18081` (Consumer), and `localhost:18082` (Analytics))
* **Prometheus Server**: `http://localhost:19090`
* **Grafana Dashboard**: `http://localhost:13000` (User/Password: `admin` / `admin`)

---

## Operations & Makefile Commands

* **Launch the Platform**: `make up`
* **Stop the Platform**: `make down` (Clears postgres volumes and kafka topics)
* **Tailing Logs**: `make logs`
* **Inject Seed Data**: `make seed` (Sends mock payment and signup events using curl to port 18080)
* **Run Tests**: `make test` (Executes the Go unit testing suite inside docker)

---

## Distributed Tracing & Logging Flow

1. An HTTP request hits `POST /events`.
2. Middleware creates a unique UUID `X-Request-ID` and inserts it into the logger context.
3. The producer publishes this JSON payload enclosing `request_id` to Kafka.
4. The consumer reads the message, extracts `request_id`, and configures the worker's structured logger.
5. If the database insertion fails, warnings are printed with the matching request ID, making it trivial to trace errors across the network boundaries.

```json
{"time":"2026-06-05T13:00:00Z","level":"INFO","msg":"handled request","service":"producer-service","request_id":"c6b3e64d-df7b-4b13-8d6e-df8d8c36691a","method":"POST","path":"/events","status":202,"latency_ms":12}
{"time":"2026-06-05T13:00:00Z","level":"INFO","msg":"Worker successfully stored event","service":"consumer-service","request_id":"c6b3e64d-df7b-4b13-8d6e-df8d8c36691a","worker_id":3,"user_id":"101","event_type":"payment_success"}
```

---

## Dashboard Visuals
*(Dashboard configurations are pre-provisioned. Access the dashboard via Grafana at `http://localhost:13000`)*

### Platform Monitoring Dashboard Screenshot Placeholder
![Dashboard Preview Placeholder](https://raw.githubusercontent.com/grafana/grafana/main/public/img/grafana_icon.svg)
