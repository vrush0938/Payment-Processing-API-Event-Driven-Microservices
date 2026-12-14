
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
| api-gateway | 8080 | Routing to the payment service |
| payment-service | 8081 | CRUD payments, publishes events |
| notification-service | — | Consumes events, sends alerts |

## Tech Stack

- **Go 1.21** — all services
- **PostgreSQL 15** — payment persistence
- **Apache Kafka** — async event streaming
- **Docker / Docker Compose** — local orchestration

## Getting Started
```bash
git clone https://github.com/vrush0938/Payment-api
cd Payment-api
docker compose up --build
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
go test ./...
```

## Running on Kubernetes (kind)
```bash
kind create cluster --name payments
for svc in api-gateway payment-service notification-service; do
  docker build -f $svc/Dockerfile -t $svc:dev .
  kind load docker-image $svc:dev --name payments
done
kubectl apply -k k8s
kubectl -n payments get pods -w
kubectl -n payments port-forward svc/api-gateway 8080:8080
```
Manifests are in `k8s/`: PostgreSQL as a StatefulSet with a persistent volume, single-node Kafka in KRaft mode,
and a Deployment, Service, probes and resource limits for each Go service. CI deploys the stack to a kind
cluster and sends a payment through the gateway on every push.

## Design Decisions

- **Event-driven**: payments publish to Kafka so downstream services (notifications,
  analytics) are fully decoupled
- **Idempotency-ready**: UUID-based payment IDs prevent duplicate processing
- **Separation of concerns**: gateway handles routing, service owns business logic
- **Production patterns**: structured logging, health checks, graceful error handling
=======
# Payment-api
Built a distributed payment processing API in Go with PostgreSQL, Kafka event streaming, and Docker orchestration across 3 microservices. - Implemented API Gateway pattern, async event-driven notifications, and UUID-based idempotent payment handling.
>>>>>>> e214ee74065aa5b89e9f760092e07552739c2899
