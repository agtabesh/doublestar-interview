# Financial Transfer Service

A financial transfer system built with **Go** and **Clean/Hexagonal Architecture**, using the **Saga pattern** for reliable distributed transaction orchestration. Transfers are processed asynchronously through a multi-step pipeline with automatic compensation on failure, ensuring data consistency without distributed locks. The system is designed to be infrastructure-light for development while remaining production-ready through pluggable port interfaces.

## High-Level Architecture

![Architecture Diagram](./doc/architecture.png)

The system follows **Hexagonal Architecture** (Ports & Adapters), where the domain core defines port interfaces and infrastructure provides concrete implementations:

- **SQLite** (in-memory, WAL mode) — embedded database for development; the `Repository` port allows swapping to PostgreSQL or CockroachDB
- **Channel event queue** (buffered, capacity 100) — in-process event bus; the `Queue` port enables migration to Kafka or RabbitMQ
- **Google Wire** — compile-time dependency injection with an explicit, verifiable dependency graph
- **Polling saga workers** (500ms ticker) — four goroutines process each transfer step independently

Key architectural patterns:

- **Saga pattern** — each transfer progresses through 4 independent steps (Debit → Credit → Record → Notify), each committed to the database individually. Failures trigger compensating transactions rather than distributed rollbacks
- **Lightweight CQRS** — an append-only `ledger` table serves as a read-optimized query model for reports and reconciliation, separate from the write-optimized `transaction_entries`
- **Decoupling** — `Repository`, `Queue`, and `Notifier` interfaces isolate business logic from infrastructure. Swapping storage, event bus, or notification channels requires no changes to core services

### Scaling & Data

- **Database sharding** — `accounts` and `transaction_entries` can be sharded by `account_id`, placing all entries for a given account on the same shard for consistent balance calculations. `transactions` can be sharded by transaction ID. The `ledger` read model can be sharded independently or replicated across read-only nodes for query isolation.
- **Materialized views** — The append-only `ledger` table (populated by the RecordWorker at saga completion) already functions as an application-level materialized view. Additional views can be derived for reporting: daily balance snapshots per account, transaction volume aggregates, and reconciliation summaries — refreshed periodically or updated incrementally via the event bus.
- **CQRS separation** — Write operations use `transaction_entries` while reads use `ledger`, enabling independent scaling of read replicas. The `ledger` can be migrated to a columnar store (e.g., ClickHouse) for analytical queries without affecting transactional throughput.
- **Event-driven propagation** — `TransferEvent` published on every completed transaction provides a natural integration point for building materialized views and replicating data to other stores asynchronously.

### Module Map

| Package | Responsibility |
|---------|---------------|
| `cmd/app` | Composition root (Wire initialization, server lifecycle) |
| `internal/financial/core/domain` | Domain aggregates (Account, Transaction, LedgerEntry, Notification, errors) |
| `internal/financial/core/port` | Repository, Queue, Notifier interfaces |
| `internal/financial/core/service` | Business logic orchestration |
| `internal/financial/core/notifyservice` | Notification domain service |
| `internal/financial/core/worker` | Saga step processors (Debit, Credit, Record, Notify) |
| `internal/financial/impl/repo/sql` | SQLite repository |
| `internal/financial/impl/queue/channel` | Buffered channel event queue + consumer |
| `internal/financial/impl/notifier/logger` | Logger-based notification |
| `internal/financial/api/http` | Fiber v3 HTTP handlers + DTOs |
| `internal/shared/middleware` | API-Key auth + rate limiting |
| `pkg/breaker` | Circuit breaker |
| `infra` | Cross-cutting (SQLite, ULID, Fiber, idempotency, logger) |
| `config` | Viper-based configuration |

## Saga State Machine

![State Machine](./doc/state-machine.png)

Each transfer moves through a 5-state pipeline processed by 4 polling workers:

| Worker | Transition |
|--------|-----------|
| **DebitWorker** | PENDING → DEBITED |
| **CreditWorker** | DEBITED → CREDITED |
| **RecordWorker** | CREDITED → RECORDED |
| **NotifyWorker** | RECORDED → DONE |

**Compensation** — When the CreditWorker cannot complete (target account missing or inactive), the system automatically reverses the previous debit by creating a REFUND entry, restoring the source balance, and marking the transaction as FAILED. This is the Saga pattern's compensating transaction mechanism.

## Consistency & Resilience

- **Optimistic locking** — all write operations use version columns with `UPDATE ... WHERE id = ? AND version = ?`, rejecting concurrent modifications
- **Two-layer idempotency** — transfers are idempotent via a deterministic SHA-256 Saga ID (scoped to a 5-minute window) and a unique database constraint on transaction entries
- **Circuit breaker** — event queue publishes and notifications are wrapped in a circuit breaker (60s interval, 30s timeout, 50% failure threshold) to prevent cascading failures
- **Graceful shutdown** — on SIGINT/SIGTERM, the server drains active requests for up to 10 seconds before stopping workers
- **Panic recovery** — consumer goroutines are guarded with `defer recover()` to prevent individual crashes from bringing down the service

## Observability

- **Structured logging** — `slog` with JSON output in production, Text output in development, including source file and line information
- **Liveness endpoint** — `GET /health` returns `{"status": "ok"}` for orchestrator health probes
- **Context propagation** — `context.Context` is threaded through every public method, providing a seam for OpenTelemetry distributed tracing integration
- Distributed tracing and application metrics are not yet implemented

## Security

- **API-Key authentication** — all routes except `/health` require a non-empty `API-Key` header
- **Rate limiting** — per-IP sliding window, configurable via environment variables (`RATE_LIMIT_ENABLED`, `RATE_LIMIT_REQUESTS`, `RATE_LIMIT_WINDOW_SEC`). Default: 100 requests per 60 seconds per key
- **Parameterized queries** — all SQL uses parameterized statements, eliminating injection risk

## Tech Stack

| Component | Library |
|-----------|---------|
| Language | Go 1.21+ |
| HTTP Framework | Fiber v3 |
| Database | modernc.org/sqlite |
| Dependency Injection | Google Wire |
| ID Generation | oklog/ulid/v2 |
| Circuit Breaker | sony/gobreaker |
| Configuration | spf13/viper |
| Logging | slog (stdlib) |
| Testing | stretchr/testify |

## API Reference

All endpoints except `/health` require the `API-Key` header.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness probe |
| POST | `/accounts` | Create an account |
| GET | `/accounts/:id` | Get account details |
| POST | `/transactions/transfer` | Initiate a transfer (idempotent) |
| GET | `/transactions/:id` | Get transaction status |
| GET | `/ledger` | Query ledger entries |

## Running the Project

```bash
make test          # Run all tests with -race
make benchmark     # Run benchmarks
go run ./cmd/main.go                    # Start on :8001
FIBER_PORT=9000 go run ./cmd/main.go    # Custom port
```

## Testing

- **135 test functions** across 10 packages, all executed with `-race` (enforced in Makefile)
- **Full lifecycle tests** — invoke all 4 saga workers in sequence and verify the final transaction state
- **Concurrent lifecycle tests** — run multiple goroutines executing all 4 worker types simultaneously to validate thread safety
- **Spy implementations** — `spyNotifier` and `spyQueue` capture side effects for verification without real infrastructure
- **Worker unit tests** — each saga step tested in isolation covering success, failure, compensation, and idempotency scenarios
