# Payment API — Go Microservices

A production-inspired payment processing system built in Go, demonstrating microservices
architecture, event-driven design, and financial API patterns.

## Architecture
```
Client → API Gateway (8080) → Payment Service (8081) → PostgreSQL
                                       ↓
                                     Kafka
                                       ↓
                              Notification Service
```

## Services

| Service | Port | Responsibility |
|---|---|---|
| api-gateway | 8080 | Routing, auth middleware |
| payment-service | 8081 | CRUD payments, publishes events |
| notification-service | — | Consumes events, sends alerts |

## Tech Stack

- **Go 1.21** — all services
- **PostgreSQL 15** — payment persistence
- **Apache Kafka** — async event streaming
- **Docker / Docker Compose** — local orchestration

## Getting Started
```bash
git clone https://github.com/vrashabh/payment-api
cd payment-api
docker-compose up --build
```

## API Endpoints

### Create Payment
```bash
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Content-Type: application/json" \
  -d '{"user_id":"usr_123","amount":49.99,"currency":"EUR"}'
```

### Get Payment
```bash
curl http://localhost:8080/api/v1/payments/{id}
```

### List Payments by User
```bash
curl http://localhost:8080/api/v1/payments?user_id=usr_123
```

## Running Tests
```bash
cd payment-service && go test ./...
```

## Design Decisions

- **Event-driven**: payments publish to Kafka so downstream services (notifications,
  analytics) are fully decoupled
- **Idempotency-ready**: UUID-based payment IDs prevent duplicate processing
- **Separation of concerns**: gateway handles routing/auth, service owns business logic
- **Production patterns**: structured logging, health checks, graceful error handling