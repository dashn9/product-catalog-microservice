# Product Catalog Service

A Go service implementing DDD + Clean Architecture + CQRS over Google Cloud Spanner.

## Setup

### 1. Start Spanner emulator
```bash
docker-compose up -d
```

### 2. Apply migrations
The migration file is `migrations/001_initial_schema.sql`.
Apply it via the Spanner emulator's admin API or with the `gcloud spanner databases ddl update` command:

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
gcloud spanner instances create test-instance \
  --config=emulator-config --nodes=1 --project=test-project

gcloud spanner databases create product-catalog \
  --instance=test-instance --project=test-project

gcloud spanner databases ddl update product-catalog \
  --instance=test-instance --project=test-project \
  --ddl-file=migrations/001_initial_schema.sql
```

### 3. Run tests
```bash
# Unit tests (no emulator needed)
go test ./internal/app/product/domain/... -v

# E2E tests
SPANNER_EMULATOR_HOST=localhost:9010 \
SPANNER_PROJECT=test-project \
SPANNER_INSTANCE=test-instance \
SPANNER_DATABASE=product-catalog \
go test ./tests/e2e/... -v -timeout 60s

# Stress / benchmarks
SPANNER_EMULATOR_HOST=localhost:9010 \
SPANNER_PROJECT=test-project \
SPANNER_INSTANCE=test-instance \
SPANNER_DATABASE=product-catalog \
go test ./tests/stress/... -bench=. -benchmem -benchtime=10s
```

### 4. Start gRPC server
```bash
SPANNER_EMULATOR_HOST=localhost:9010 \
go run ./cmd/server/main.go \
  --project=test-project \
  --instance=test-instance \
  --database=product-catalog \
  --port=50051
```

### 5. Compile proto (optional — stub already in gen/)
```bash
protoc \
  --go_out=gen --go_opt=paths=source_relative \
  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
  proto/product/v1/product_service.proto
```
Delete `gen/product/v1/stub.go` after generating.

---

## Architecture decisions

### `github.com/Vektor-AI/commitplan` is not a public package
The spec requires this package. It is re-implemented locally in `internal/pkg/committer` using `cloud.google.com/go/spanner` directly. The interface is identical — swap it in when the real package is available.

### Proto stubs in gen/
`gen/product/v1/stub.go` contains hand-written Go structs that mirror what `protoc-gen-go` would generate. This keeps the code compilable without a proto toolchain. Replace with real generated files when ready.

### Money storage
`base_price` is stored as two `INT64` columns (`numerator`, `denominator`) to avoid any floating-point loss. All arithmetic uses `*big.Rat`.

### Discount storage
`discount_percent` is a Spanner `NUMERIC` column (maps to `*big.Rat` in Go). Start/end dates are separate `TIMESTAMP` columns.

### Read model bypasses domain
Query handlers (`get_product`, `list_products`) read directly from Spanner via `SpannerReadModel` without loading domain aggregates. Effective price is computed by `PricingCalculator` (domain service) using the raw row data.

### Outbox processor not implemented
Events are written atomically with the business mutation but no background processor reads and publishes them. Add a polling worker or CDC-based publisher on top of the `outbox_events` table.

### No optimistic locking
Concurrent updates use Spanner's last-write-wins semantics. Add a `version INT64` column and use `ReadWriteTransaction` with a version check for true optimistic concurrency control.
