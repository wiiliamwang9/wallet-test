# Web3 Wallet Service (Go)

A centralized electronic wallet backend service built with Go — Complete implementation with deposit, withdrawal, transfer, and balance query operations.

This repository demonstrates a production-ready engineering scaffold with best practices for service operations, database management, comprehensive testing, and CI integration.

> **Language:** Go 1.22.4
> **Database:** PostgreSQL 15+

---

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Project Structure](#project-structure)
- [Key Design Decisions](#key-design-decisions)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Database Schema](#database-schema)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Development Commands](#development-commands)

---

## Architecture Overview

The wallet service follows a clean architecture pattern with clear separation of concerns:

- **API Layer** (`internal/api`): HTTP handlers and routing
- **Service Layer** (`internal/app`): Business logic and transaction orchestration
- **Repository Layer** (`internal/repository`): Database operations
- **Model Layer** (`internal/model`): Domain models and validation

This layered architecture makes the business logic reusable and easily replaceable (e.g., swap HTTP for gRPC or CLI).

---

## Project Structure

```
web3-wallet/
├── cmd/
│   └── server/
│       └── main.go              # Server entry point
├── internal/
│   ├── model/                   # Domain models
│   │   ├── user.go
│   │   ├── wallet.go
│   │   ├── transaction.go
│   │   └── errors.go
│   ├── repository/              # Database operations
│   │   ├── user_repo.go
│   │   ├── wallet_repo.go
│   │   └── transaction_repo.go
│   ├── app/                     # Business logic layer
│   │   ├── user_service.go
│   │   ├── wallet_service.go
│   │   └── transfer_service.go
│   ├── api/                     # HTTP handlers
│   │   ├── handler.go
│   │   ├── user_handler.go
│   │   ├── wallet_handler.go
│   │   ├── transfer_handler.go
│   │   └── router.go
│   └── config/                  # Configuration
│       └── config.go
├── migrations/                  # SQL migrations
│   ├── 001_create_users.up.sql
│   ├── 001_create_users.down.sql
│   ├── 002_create_wallets.up.sql
│   ├── 002_create_wallets.down.sql
│   ├── 003_create_transactions.up.sql
│   └── 003_create_transactions.down.sql
├── tests/
│   ├── unit/                    # Unit tests
│   ├── integration/             # Integration tests
│   └── concurrency/             # Concurrency tests
├── docker-compose.yml
├── Makefile
├── .env.example
├── go.mod
└── README.md
```

---

## Key Design Decisions

### 1. **Integer Storage for Amounts**
All monetary amounts are stored as integers in the smallest currency unit (e.g., cents for USD, satoshis for BTC) to avoid floating-point precision errors.

### 2. **Consistency Guarantees**
- All transfers execute within a single database transaction
- Uses `SELECT ... FOR UPDATE` for row-level locking
- Wallets are locked in ascending order by ID to prevent deadlocks

### 3. **Idempotency**
- All deposit, withdraw, and transfer operations support idempotency keys
- Prevents duplicate transactions from network retries or client errors
- Returns existing transaction if idempotency key is reused

### 4. **Audit Trail**
- The `transactions` table serves as an immutable audit log
- Records all operations with timestamps and metadata
- Never deleted or modified after creation

### 5. **Reusable Business Logic**
- Business logic is encapsulated in the `internal/app` service layer
- HTTP handlers are thin wrappers that call service methods
- Easy to add CLI, gRPC, or other interfaces without duplicating logic

---

## Prerequisites

- **Go** >= 1.22.4
- **Docker** and **Docker Compose** (for PostgreSQL)
- **Make** (for development commands)
- **golangci-lint** (optional, for linting)

---

## Quick Start

### 1. Clone the Repository

```bash
git clone <repo-url>
cd web3-wallet
```

### 2. Start PostgreSQL with Docker Compose

```bash
make deps-up
```

This will start a PostgreSQL container on port 5432.

### 3. Set Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Or set the environment variables manually:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/wallet_db?sslmode=disable"
export PORT=8080
```

### 4. Run Database Migrations

```bash
make migrate-up
```

### 5. Start the Server

```bash
make run
```

The server will start on `http://localhost:8080`

---

## Configuration

The service reads configuration from environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | *Required* |
| `PORT` | HTTP server port | `8080` |

### Example `.env` file:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/wallet_db?sslmode=disable
PORT=8080
```

---

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Wallets Table

```sql
CREATE TABLE wallets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    currency VARCHAR(10) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    version BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Transactions Table

```sql
CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    tx_type transaction_type NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    currency VARCHAR(10) NOT NULL,
    from_wallet_id BIGINT REFERENCES wallets(id),
    to_wallet_id BIGINT REFERENCES wallets(id),
    status transaction_status NOT NULL DEFAULT 'pending',
    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

See `migrations/` for complete schema definitions.

---

## API Documentation

### Base URL: `http://localhost:8080`

### User Endpoints

#### Create User
```bash
POST /users
Content-Type: application/json

{
  "username": "alice"
}
```

**Response:**
```json
{
  "id": 1,
  "username": "alice",
  "created_at": "2025-01-15T10:30:00Z"
}
```

#### Get User
```bash
GET /users/{id}
```

---

### Wallet Endpoints

#### Create Wallet
```bash
POST /wallets
Content-Type: application/json

{
  "user_id": 1,
  "currency": "USD"
}
```

**Response:**
```json
{
  "id": 1,
  "user_id": 1,
  "currency": "USD",
  "balance": 0,
  "version": 0,
  "created_at": "2025-01-15T10:31:00Z",
  "updated_at": "2025-01-15T10:31:00Z"
}
```

#### Get Wallet
```bash
GET /wallets/{id}
```

#### Get Wallet Balance
```bash
GET /wallets/{id}/balance
```

**Response:**
```json
{
  "wallet_id": 1,
  "balance": 1000,
  "currency": "USD"
}
```

#### Deposit Funds
```bash
POST /wallets/{id}/deposit
Content-Type: application/json

{
  "amount": 1000,
  "idempotency_key": "deposit-unique-key-1"
}
```

**Note:** Amount is in smallest unit (e.g., 1000 = $10.00 USD)

#### Withdraw Funds
```bash
POST /wallets/{id}/withdraw
Content-Type: application/json

{
  "amount": 500,
  "idempotency_key": "withdraw-unique-key-1"
}
```

---

### Transfer Endpoints

#### Transfer Between Wallets
```bash
POST /transfers
Content-Type: application/json

{
  "from_wallet_id": 1,
  "to_wallet_id": 2,
  "amount": 500,
  "idempotency_key": "transfer-unique-key-1"
}
```

**Response:**
```json
{
  "id": 5,
  "tx_type": "transfer",
  "amount": 500,
  "currency": "USD",
  "from_wallet_id": 1,
  "to_wallet_id": 2,
  "status": "completed",
  "idempotency_key": "transfer-unique-key-1",
  "created_at": "2025-01-15T10:35:00Z"
}
```

---

### Transaction Endpoints

#### Get Transaction
```bash
GET /transactions/{id}
```

#### List Transactions
```bash
GET /transactions?limit=50&offset=0
```

#### Get Wallet Transactions
```bash
GET /wallets/{id}/transactions?limit=50&offset=0
```

---

## Testing

The project includes three levels of testing:

### 1. Unit Tests

Tests individual components with mocked dependencies.

```bash
make test-unit
```

**Coverage:**
- Model validation
- Service layer logic
- Error handling

### 2. Integration Tests

Tests the complete flow with a real PostgreSQL database.

```bash
# Start PostgreSQL first
make deps-up

# Run integration tests
make test-integration
```

**Coverage:**
- Full API workflows
- Database operations
- Idempotency behavior
- Error scenarios

### 3. Concurrency Tests

Tests concurrent operations to verify locking and deadlock prevention.

```bash
# Start PostgreSQL first
make deps-up

# Run concurrency tests
make test-concurrency
```

**Coverage:**
- Concurrent transfers between same wallets
- Concurrent deposits/withdrawals
- Deadlock prevention
- Balance consistency

### Run All Tests

```bash
make test-all
```

---

## Development Commands

The `Makefile` provides convenient commands for development:

```bash
# Start PostgreSQL with Docker Compose
make deps-up

# Stop Docker services
make deps-down

# Run database migrations
make migrate-up

# Rollback migrations
make migrate-down

# Start the server
make run

# Run unit tests
make test-unit

# Run integration tests
make test-integration

# Run concurrency tests
make test-concurrency

# Run all tests
make test-all

# Run linter
make lint

# Clean build artifacts
make clean
```

---

## Example Usage

### Complete Workflow Example

```bash
# 1. Create a user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"username":"alice"}'
# Response: {"id":1,"username":"alice","created_at":"..."}

# 2. Create another user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"username":"bob"}'
# Response: {"id":2,"username":"bob","created_at":"..."}

# 3. Create wallet for Alice (USD)
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"currency":"USD"}'
# Response: {"id":1,"user_id":1,"currency":"USD","balance":0,...}

# 4. Create wallet for Bob (USD)
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{"user_id":2,"currency":"USD"}'
# Response: {"id":2,"user_id":2,"currency":"USD","balance":0,...}

# 5. Deposit $100.00 (10000 cents) to Alice's wallet
curl -X POST http://localhost:8080/wallets/1/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount":10000,"idempotency_key":"deposit-alice-1"}'

# 6. Check Alice's balance
curl http://localhost:8080/wallets/1/balance
# Response: {"wallet_id":1,"balance":10000,"currency":"USD"}

# 7. Transfer $30.00 (3000 cents) from Alice to Bob
curl -X POST http://localhost:8080/transfers \
  -H "Content-Type: application/json" \
  -d '{"from_wallet_id":1,"to_wallet_id":2,"amount":3000,"idempotency_key":"transfer-1"}'

# 8. Check both balances
curl http://localhost:8080/wallets/1/balance
# Response: {"wallet_id":1,"balance":7000,"currency":"USD"}

curl http://localhost:8080/wallets/2/balance
# Response: {"wallet_id":2,"balance":3000,"currency":"USD"}

# 9. View transaction history for Alice's wallet
curl http://localhost:8080/wallets/1/transactions
```

---

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful operation
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request parameters
- `402 Payment Required` - Insufficient funds
- `404 Not Found` - Resource not found
- `409 Conflict` - Duplicate resource (e.g., username exists)
- `500 Internal Server Error` - Server error

**Error Response Format:**
```json
{
  "error": "insufficient funds"
}
```

---

## Security Considerations

1. **SQL Injection Protection**: All queries use parameterized statements
2. **Race Condition Prevention**: Database-level locking with `SELECT FOR UPDATE`
3. **Idempotency**: Prevents duplicate transactions from retries
4. **Input Validation**: All requests are validated before processing
5. **Balance Constraints**: Database CHECK constraints prevent negative balances

---

## License

MIT License

---

## Contact

For questions or issues, please open an issue on GitHub.
