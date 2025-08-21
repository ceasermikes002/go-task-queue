# Go Task Queue

A simple, distributed task queue built with Go, Redis, and Prometheus metrics. Supports job status tracking, retries, metrics, and distributed workers.

## Features
- REST API for enqueuing jobs
- Worker(s) for processing jobs
- Job status tracking (pending → running → success/failure)
- Automatic retries for failed jobs
- Prometheus metrics for observability
- Docker & Docker Compose for easy deployment

## Getting Started

### Prerequisites
- Docker & Docker Compose

### Build and Run

1. **Build the Docker image:**
   ```sh
   docker build -t yourname/go-task-queue .
   ```
2. **Start all services:**
   ```sh
   docker compose up -d
   ```
   This will start Redis, the API server, and a worker.

### API Usage
- **Enqueue a job:**
  ```sh
  curl -X POST http://localhost:8080/enqueue \
    -H "Content-Type: application/json" \
    -d '{"type":"email","payload":"hello@example.com"}'
  ```
- **Prometheus metrics:**
  - Visit [http://localhost:8080/metrics](http://localhost:8080/metrics)

## Scaling Workers
To run more workers:
```sh
docker compose up -d --scale worker=5
```

## Project Structure
- `cmd/server` - API server
- `cmd/worker` - Worker process
- `internal/models` - Job model
- `internal/queue` - Redis queue logic
- `docker-compose.yml` - Multi-service setup
- `Dockerfile` - Multi-stage build

## Production
- Use Kubernetes for advanced scaling and deployment.
- Configure environment variables for Redis host, etc.

## License
MIT
