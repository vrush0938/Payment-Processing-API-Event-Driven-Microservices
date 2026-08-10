
# Payment Processing API – Event-Driven Microservices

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
=======
# Payment-api
Built a distributed payment processing API in Go with PostgreSQL, Kafka event streaming, and Docker orchestration across 3 microservices. - Implemented API Gateway pattern, async event-driven notifications, and UUID-based idempotent payment handling.
>>>>>>> e214ee74065aa5b89e9f760092e07552739c2899
