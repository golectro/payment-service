# Golectro Payment Service

[![CI](https://github.com/golectro/payment-service/actions/workflows/ci.yml/badge.svg)](https://github.com/golectro/payment-service/actions/workflows/ci.yml)

Invoices and payments through Xendit. Part of [Golectro](https://github.com/golectro), an e-commerce backend built as four Go microservices.

## Responsibilities
- Creates Xendit invoices for orders, reading the order from the Order service (gRPC).
- Receives Xendit callbacks, checked against the `x-callback-token` header in constant time (all callbacks are refused
  while `XENDIT_TOKEN` is empty), updates the invoice, and publishes a payment event to Kafka for the Order service.

## REST API
Base path `/api/v1`. Endpoints marked 🔒 need a Keycloak access token (`Authorization: Bearer …`), verified against the
realm's JWKS.

| Method | Path | Description |
|---|---|---|
| POST | `/payment/invoice` 🔒 | Create an invoice for an order |
| GET | `/payment/invoice` 🔒 | My invoices |
| DELETE | `/payment/invoice/:id` 🔒 | Delete an invoice |
| POST | `/payment/xendit/callback` | Xendit callback (requires `x-callback-token`) |

## gRPC
Client only: Order service (`GRPC_ORDER_SERVICE`).

## Events
Publishes to `KAFKA_TOPIC` after each Xendit callback; the Order service consumes it.

## Tech
Go, Gin, GORM, MySQL, gRPC, Kafka (segmentio/kafka-go), Xendit, Redis (rate limiting), MongoDB (request logs), Keycloak (JWT/JWKS), Docker.

## Configuration
Copy `.env.example` to `.env` and fill in the values. Required services: MySQL, Redis, MongoDB, Kafka, Keycloak, a Xendit account, and the Order service.

## Run locally
```bash
cp .env.example .env
go run ./cmd/web --create-db --migrate --run   # first run
go run ./cmd/web --run                          # afterwards
```
Flags can be combined: `--create-db`, `--drop-db`, `--drop-table`, `--migrate`, `--seed`, `--run`.
With Docker: `docker compose up -d --build`.

## CI
GitHub Actions runs `gofmt`, `go build`, `go vet`, and `go test -race` on every push and pull request
(`.github/workflows/ci.yml`). The VPS deployment workflow (`deploy.yml`) is manual only.

## License
See [LICENSE](LICENSE).
