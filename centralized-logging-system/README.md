# Centralized Logging System

A microservices-based centralized logging system implemented in Golang and Docker.

## Architecture

The system consists of three microservices:

1.  **Client**: Simulates multiple client microservices generating logs (Linux/Windows).
2.  **Log Collector**: Listens for logs (TCP/UDP), parses, validates, enriches (blacklist check), and forwards them.
3.  **Central Logging Server**: Ingests logs, stores them (file-based), and provides a Query API.

## Features

- **Microservices**: Independent services for generation, collection, and storage.
- **Concurrency**: Uses Goroutines and Worker Pools for high performance.
- **Event-Driven**: Non-blocking log processing.
- **Dockerized**: Easy deployment with `docker-compose`.
- **Metrics**: Exposes Prometheus-style metrics for monitoring.
- **Query API**: Filter logs by service, level, username, and blacklist status. Support for sorting.

## Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)

## Getting Started

1.  **Clone the repository** (if applicable).
2.  **Run with Docker Compose**:
    ```bash
    docker-compose up --build
    ```
3.  **Verify Services**:
    - **Log Collector**: Listening on port 9000 (TCP/UDP). Metrics on port 8081.
    - **Log Server**: API on port 8082. Metrics on port 8083.
    - **Clients**: Generating logs in the background.

## API Usage

### Query Logs

**Endpoint**: `GET http://localhost:8082/logs`

**Parameters**:
- `limit`: Number of logs to return (default: 10).
- `sort`: Sort field (e.g., `timestamp` for ascending). Default is descending (newest first).
- `service`: Filter by event category (e.g., `linux.sshd`).
- `level`: Filter by severity (e.g., `WARN`).
- `username`: Filter by username.
- `is.blacklisted`: Filter by blacklist status (`true`/`false`).

**Examples**:

```bash
# Get latest 5 logs
curl "http://localhost:8082/logs?limit=5"

# Get logs for user 'root'
curl "http://localhost:8082/logs?username=root"

# Get blacklisted logs
curl "http://localhost:8082/logs?is.blacklisted=true"

# Get logs sorted by timestamp (oldest first)
curl "http://localhost:8082/logs?sort=timestamp"
```

## Metrics

Each service exposes metrics at `/metrics`:

- **Collector**: `http://localhost:8081/metrics` (Received, Processed, Forwarded, By Category, By Severity)
- **Server**: `http://localhost:8083/metrics` (Ingested, By Category, By Severity)

## Automated Testing

We have implemented a comprehensive automated testing suite including unit tests and end-to-end integration tests.

### Option 1: Local Automation (PowerShell)
To run all tests automatically on Windows:

```powershell
.\test.ps1
```

### Option 2: Manual Execution
To run unit tests for individual services:

```bash
cd client && go test ./...
cd ../collector && go test ./...
cd ../server && go test ./...
```

To run integration tests (requires Docker services running):

```bash
cd integration_tests && go test ./...
```

### CI/CD Pipeline
A GitHub Actions workflow is included in `.github/workflows/test.yml`. It automatically builds the containers and runs all tests on every push to `main`.
