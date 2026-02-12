# Product Catalog Service

A production-grade Product Catalog Service implementing DDD, Clean Architecture, and CQRS patterns with Google Cloud Spanner.

## Architecture

This service follows strict architectural boundaries:

- **Domain Layer**: Pure business logic with no external dependencies
- **Application Layer**: Use cases and queries implementing business workflows
- **Infrastructure Layer**: Database repositories, gRPC handlers, and external integrations

### Key Patterns

1. **Golden Mutation Pattern**: All write operations follow: Load → Domain Logic → Build Plan → Apply
2. **CQRS**: Commands modify state through domain aggregates; queries optimize for reads
3. **Transactional Outbox**: Domain events stored atomically with state changes
4. **Change Tracking**: Repositories only update dirty fields

## Prerequisites

- Go 1.21+
- Docker & Docker Compose (for Spanner emulator)
- Protocol Buffers compiler (protoc)

## Setup

### 1. Start Spanner Emulator

```bash
docker-compose up -d
```

### 2. Create Database and Run Migrations

```bash
# Install spanner-cli or wrench for migrations
# Using gcloud CLI with emulator:
export SPANNER_EMULATOR_HOST=localhost:9010

# Create instance
gcloud spanner instances create test-instance \
  --config=emulator-config \
  --description="Test Instance" \
  --nodes=1

# Create database
gcloud spanner databases create product-catalog \
  --instance=test-instance \
  --ddl-file=migrations/001_initial_schema.sql
```

### 3. Generate Proto Files

```bash
make proto
```

### 4. Install Dependencies

```bash
go mod download
```

## Running

### Run Tests

```bash
# Set environment for emulator
export SPANNER_EMULATOR_HOST=localhost:9010
export SPANNER_PROJECT_ID=test-project
export SPANNER_INSTANCE_ID=test-instance
export SPANNER_DATABASE_ID=product-catalog

# Run E2E tests
make test
```
<img width="497" height="154" alt="image" src="https://github.com/user-attachments/assets/ce1e034e-448e-4c26-ab10-8ea91cc8b04b" />



### Run Server

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
export SPANNER_PROJECT_ID=test-project
export SPANNER_INSTANCE_ID=test-instance
export SPANNER_DATABASE_ID=product-catalog

make run
```

## Project Structure

```
product-catalog-service/
├── cmd/server/              # Application entry point
├── internal/
│   ├── app/product/
│   │   ├── domain/          # Pure business logic
│   │   ├── usecases/        # Command handlers
│   │   ├── queries/         # Query handlers
│   │   ├── contracts/       # Interfaces
│   │   └── repo/            # Repository implementations
│   ├── models/              # Database models
│   ├── services/            # DI container
│   └── pkg/                 # Shared utilities
├── proto/                   # gRPC definitions
├── migrations/              # Database schema
└── tests/e2e/              # End-to-end tests
```

## Design Decisions

### 1. Money Representation

Using `*big.Rat` for precise decimal arithmetic. Stored as numerator/denominator in database to avoid floating-point errors.

### 2. Domain Purity

Domain layer has zero external dependencies. No context, no database imports, no proto definitions. This ensures business logic is testable and portable.

### 3. Change Tracking

Products track which fields are modified. Repositories only update dirty fields, reducing database writes and potential conflicts.

### 4. Event Sourcing Lite

Domain events are captured as simple structs and stored in outbox table. No complex event sourcing infrastructure, just reliable event publishing.

### 5. Repository Pattern

Repositories return mutations but don't apply them. Use cases orchestrate the commit plan, ensuring atomic transactions across aggregates and outbox.

## API Examples

### Create Product

```bash
grpcurl -plaintext -d '{
  "name": "Laptop",
  "description": "High-performance laptop",
  "category": "Electronics",
  "base_price_numerator": 99900,
  "base_price_denominator": 100
}' localhost:50051 product.v1.ProductService/CreateProduct
```

### Apply Discount

```bash
grpcurl -plaintext -d '{
  "product_id": "uuid-here",
  "discount_percent": "20.00",
  "start_date_unix": 1234567890,
  "end_date_unix": 1234567890
}' localhost:50051 product.v1.ProductService/ApplyDiscount
```

## Testing Strategy

E2E tests verify:
- Complete business flows (create → activate → apply discount)
- Business rule enforcement (can't discount inactive products)
- Side effects (outbox events created)
- Price calculations with discounts

Unit tests cover:
- Domain logic in isolation
- Money calculations
- Discount validation

## Trade-offs

1. **No optimistic locking**: Simplified for this task. Production would add version fields.
2. **No background processor**: Outbox events stored but not processed. Production needs worker.
3. **Simple pagination**: Using offset/limit. Production might use cursor-based pagination.
4. **No caching**: Direct database reads. Production might add Redis for hot data.

## License

MIT


