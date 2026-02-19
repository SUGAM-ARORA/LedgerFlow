# LedgerFlow - Quick Start Guide

Get LedgerFlow running in 5 minutes!

## Option 1: Docker (Recommended - Easiest)

### Prerequisites
- Docker
- Docker Compose

### Steps

```bash
# Clone/navigate to repository
cd ledgerflow

# Start services (database + API)
docker-compose up --build

# Wait for output: "Server started on 0.0.0.0:8080"
```

**Done!** API is ready at `http://localhost:8080`

### Test It

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Create a transaction
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "test-topup-'$(uuidgen)'",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "topup",
    "amount": 500,
    "description": "Test top-up"
  }'

# Check balance
curl http://localhost:8080/api/v1/accounts/account-user-001/assets/asset-gold-001/balance
```

### Stop Services

```bash
docker-compose down
```

---

## Option 2: Local Development (Advanced)

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Git

### Steps

#### 1. Install Go & PostgreSQL

**macOS:**
```bash
brew install go postgresql
brew services start postgresql
```

**Ubuntu/Debian:**
```bash
sudo apt-get install golang-go postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
- Download Go: https://golang.org/dl
- Download PostgreSQL: https://www.postgresql.org/download/windows/

#### 2. Setup Database

```bash
# Create database
createdb -U postgres ledgerflow

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=ledgerflow
```

#### 3. Run Migrations & Seed Data

```bash
# On macOS/Linux:
bash scripts/seed.sh

# On Windows (using PostgreSQL command):
psql -U postgres -d ledgerflow -f scripts/seed.sql
```

#### 4. Build & Run

```bash
# Build
go build -o server ./cmd/server

# Run
./server

# Or use make
make run
```

Server starts at `http://localhost:8080`

---

## Testing the API

### 1. Health Check

```bash
curl http://localhost:8080/api/v1/health
# Response: {"status":"healthy"}
```

### 2. User Top-Up (Purchase Credits)

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "topup-user-001-'$(date +%s)'",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "topup",
    "amount": 1000,
    "description": "User purchased Gold Coins"
  }'
```

### 3. Check Balance

```bash
curl http://localhost:8080/api/v1/accounts/account-user-001/assets/asset-gold-001/balance
# Response: {"account_id":"account-user-001","asset_id":"asset-gold-001","amount":2000,...}
```

### 4. Grant Bonus

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "bonus-user-001-'$(date +%s)'",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "bonus",
    "amount": 500,
    "description": "Referral bonus"
  }'
```

### 5. User Spends Credits

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "spend-user-001-'$(date +%s)'",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "spend",
    "amount": 250,
    "description": "Purchased in-game item"
  }'
```

### 6. View Transaction History

```bash
curl "http://localhost:8080/api/v1/accounts/account-user-001/transactions"
```

### 7. View All Balances

```bash
curl "http://localhost:8080/api/v1/accounts/account-user-001/balances"
```

---

## Database Seeding

Three accounts are pre-created with starting balances:

| Account | User ID | Type | Asset | Balance |
|---------|---------|------|-------|---------|
| Alice | user-001 | user | Gold | 1,000 |
| Alice | user-001 | user | Diamond | 100 |
| Alice | user-001 | user | Loyalty Points | 500 |
| Bob | user-002 | user | Gold | 500 |
| Bob | user-002 | user | Diamond | 50 |
| Bob | user-002 | user | Loyalty Points | 250 |
| Charlie | user-003 | user | Gold | 2,000 |
| Charlie | user-003 | user | Diamond | 200 |
| Charlie | user-003 | user | Loyalty Points | 1,000 |
| Treasury | NULL | system | Gold | 1,000,000 |
| Treasury | NULL | system | Diamond | 500,000 |
| Treasury | NULL | system | Loyalty | 100,000 |

### Accounts to Use

```json
{
  "user-001": "account-user-001",
  "user-002": "account-user-002", 
  "user-003": "account-user-003",
  "system": "account-system-treasury"
}
```

### Assets to Use

```json
{
  "GOLD": "asset-gold-001",
  "DIAMOND": "asset-diamond-001",
  "LOYALTY": "asset-points-001"
}
```

---

## Key Features Implemented

✅ **Core Requirements**
- RESTful API endpoints
- Wallet top-up (purchase)
- Bonus/incentive
- Spend/purchase

✅ **Critical Constraints**
- Concurrency handling (SERIALIZABLE isolation)
- Idempotency (request deduplication)

✅ **Brownie Points**
- Deadlock avoidance (SSI isolation)
- Double-entry ledger (complete auditability)
- Containerization (Docker/docker-compose)
- Production-ready (comprehensive error handling, logging, monitoring)

---

## Project Documentation

- **[README.md](README.md)** - Comprehensive overview
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - Design decisions explained
- **[API.md](API.md)** - API examples and usage
- **[DEPLOYMENT.md](DEPLOYMENT.md)** - Production deployment guide

---

## Common Tasks

### Run Tests

```bash
make test              # Run all tests
make test-coverage     # With coverage report
```

### Format Code

```bash
make fmt              # Format code
make lint             # Check for issues
```

### Clean Build Artifacts

```bash
make clean
```

### View Server Logs

```bash
# Docker
docker-compose logs -f ledgerflow-api

# If running locally, see console output
```

### Check Database

```bash
# Connect to database
psql -U postgres -d ledgerflow

# View all assets
SELECT * FROM assets;

# View all accounts
SELECT * FROM accounts;

# View balances
SELECT * FROM balances;

# View transactions
SELECT * FROM transactions;

# View ledger entries
SELECT * FROM ledger_entries;
```

---

## Troubleshooting

### Port 8080 Already in Use

```bash
# Find process using port
lsof -i :8080

# Kill it (if safe)
kill -9 <PID>

# Or change port
export SERVER_PORT=8081
./server
```

### Database Connection Failed

```bash
# Verify PostgreSQL is running
psql -U postgres -c "SELECT version();"

# Check environment variables
echo $DB_HOST $DB_PORT $DB_USER $DB_NAME
```

### "Database does not exist"

```bash
# Create the database
createdb -U postgres ledgerflow

# Run seed script
bash scripts/seed.sh
```

### Connection Refused (Docker)

```bash
# Make sure containers are running
docker-compose ps

# Restart if needed
docker-compose restart
```

---

## Next Steps

1. **Read the README** - Understand architecture and design decisions
2. **Review API documentation** - [API.md](API.md) has all endpoints
3. **Check deployment guide** - [DEPLOYMENT.md](DEPLOYMENT.md) for cloud hosting
4. **Review code** - Start with `internal/domain/types.go`

## Architecture Overview

```
┌─────────────────────────────┐
│  HTTP Handlers              │ ← REST API
├─────────────────────────────┤
│  Service Layer              │ ← Business Logic
├─────────────────────────────┤
│  Repository Layer           │ ← Data Access
├─────────────────────────────┤
│  PostgreSQL Database        │ ← ACID Transactions
└─────────────────────────────┘

Features:
✓ SERIALIZABLE isolation (race condition prevention)
✓ Double-entry ledger (audit & integrity)
✓ Idempotency (request deduplication)
✓ Row-level locking (optimistic concurrency)
```

---

## Questions?

- Check [README.md](README.md) for detailed documentation
- Review test files in `cmd/server/main_test.go`
- Check error responses in [API.md](API.md)

---

**Happy coding! 🚀**
