# LedgerFlow API Examples

This document provides practical examples of how to use the LedgerFlow API.

## Table of Contents

1. [Authentication](#authentication)
2. [Transaction Examples](#transaction-examples)
3. [Balance Examples](#balance-examples)
4. [Error Handling](#error-handling)
5. [Batch Operations](#batch-operations)

## Authentication

Currently, LedgerFlow doesn't require API keys. In production, add JWT or OAuth2:

```bash
curl -H "Authorization: Bearer YOUR_TOKEN" \
  http://localhost:8080/api/v1/health
```

## Transaction Examples

### Scenario 1: User Purchases Credits (Top-Up)

User purchases 1000 gold coins for $9.99.

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "user-001-purchase-2024-02-19-145330",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "topup",
    "amount": 1000,
    "description": "Purchase 1000 Gold Coins - Order #12345"
  }'
```

**Response:**
```json
{
  "id": "txn-550e8400-e29b-41d4-a716-446655440000",
  "asset_id": "asset-gold-001",
  "account_id": "account-user-001",
  "type": "topup",
  "amount": 1000,
  "description": "Purchase 1000 Gold Coins - Order #12345",
  "status": "completed",
  "created_at": "2024-02-19T14:53:30Z"
}
```

### Scenario 2: System Grants Referral Bonus

System grants 500 bonus points for successful referral.

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "referral-bonus-user-001-2024-02-19-150000",
    "asset_id": "asset-points-001",
    "account_id": "account-user-001",
    "type": "bonus",
    "amount": 500,
    "description": "Referral bonus - referred user_002"
  }'
```

**Response:**
```json
{
  "id": "txn-660f9511-f40c-52e5-b827-557766551111",
  "asset_id": "asset-points-001",
  "account_id": "account-user-001",
  "type": "bonus",
  "amount": 500,
  "description": "Referral bonus - referred user_002",
  "status": "completed",
  "created_at": "2024-02-19T15:00:00Z"
}
```

### Scenario 3: User Spends Credits

User spends 250 gold coins to buy a cosmetic item.

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "user-001-purchase-item-123-2024-02-19-151530",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "spend",
    "amount": 250,
    "description": "Purchase Item #123 - Legendary Armor"
  }'
```

**Response:**
```json
{
  "id": "txn-770f11622-g51d-63f6-c938-668877662222",
  "asset_id": "asset-gold-001",
  "account_id": "account-user-001",
  "type": "spend",
  "amount": 250,
  "description": "Purchase Item #123 - Legendary Armor",
  "status": "completed",
  "created_at": "2024-02-19T15:15:30Z"
}
```

### Error: Spending More Than Balance

If a user tries to spend more than their available balance:

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "user-001-overspend-2024-02-19-152000",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "spend",
    "amount": 10000,
    "description": "Try to buy something too expensive"
  }'
```

**Error Response (400):**
```json
{
  "code": "INSUFFICIENT_BALANCE",
  "message": "insufficient balance"
}
```

## Balance Examples

### Check Single Asset Balance

Get the current gold coin balance for a user:

```bash
curl http://localhost:8080/api/v1/accounts/account-user-001/assets/asset-gold-001/balance
```

**Response:**
```json
{
  "account_id": "account-user-001",
  "asset_id": "asset-gold-001",
  "amount": 1750,
  "asset": {
    "id": "asset-gold-001",
    "code": "GOLD",
    "name": "Gold Coins",
    "description": "In-game premium currency"
  }
}
```

### Check All Balances for User

Get all asset balances for a user:

```bash
curl http://localhost:8080/api/v1/accounts/account-user-001/balances
```

**Response:**
```json
{
  "balances": [
    {
      "account_id": "account-user-001",
      "asset_id": "asset-gold-001",
      "amount": 1750,
      "asset": {
        "id": "asset-gold-001",
        "code": "GOLD",
        "name": "Gold Coins",
        "description": "In-game premium currency"
      }
    },
    {
      "account_id": "account-user-001",
      "asset_id": "asset-diamond-001",
      "amount": 350,
      "asset": {
        "id": "asset-diamond-001",
        "code": "DIAMOND",
        "name": "Diamonds",
        "description": "Premium rare currency"
      }
    },
    {
      "account_id": "account-user-001",
      "asset_id": "asset-points-001",
      "amount": 2500,
      "asset": {
        "id": "asset-points-001",
        "code": "LOYALTY",
        "name": "Loyalty Points",
        "description": "Reward points for user engagement"
      }
    }
  ]
}
```

## Transaction History

### Get User's Transaction History

Retrieve all transactions for a user with pagination:

```bash
curl "http://localhost:8080/api/v1/accounts/account-user-001/transactions?limit=10&offset=0"
```

**Response:**
```json
{
  "transactions": [
    {
      "id": "txn-770f11622-g51d-63f6-c938-668877662222",
      "asset_id": "asset-gold-001",
      "account_id": "account-user-001",
      "type": "spend",
      "amount": 250,
      "description": "Purchase Item #123 - Legendary Armor",
      "status": "completed",
      "created_at": "2024-02-19T15:15:30Z"
    },
    {
      "id": "txn-660f9511-f40c-52e5-b827-557766551111",
      "asset_id": "asset-points-001",
      "account_id": "account-user-001",
      "type": "bonus",
      "amount": 500,
      "description": "Referral bonus - referred user_002",
      "status": "completed",
      "created_at": "2024-02-19T15:00:00Z"
    },
    {
      "id": "txn-550e8400-e29b-41d4-a716-446655440000",
      "asset_id": "asset-gold-001",
      "account_id": "account-user-001",
      "type": "topup",
      "amount": 1000,
      "description": "Purchase 1000 Gold Coins - Order #12345",
      "status": "completed",
      "created_at": "2024-02-19T14:53:30Z"
    }
  ]
}
```

## Error Handling

### Invalid Amount

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "test-invalid-amount",
    "asset_id": "asset-gold-001",
    "account_id": "account-user-001",
    "type": "spend",
    "amount": -100
  }'
```

**Error Response (400):**
```json
{
  "code": "INVALID_AMOUNT",
  "message": "amount must be greater than zero"
}
```

### Account Not Found

```bash
curl http://localhost:8080/api/v1/accounts/invalid-account-id/assets/asset-gold-001/balance
```

**Error Response (404):**
```json
{
  "code": "ACCOUNT_NOT_FOUND",
  "message": "account not found: invalid-account-id"
}
```

### Asset Not Found

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "test-invalid-asset",
    "asset_id": "invalid-asset-id",
    "account_id": "account-user-001",
    "type": "topup",
    "amount": 100
  }'
```

**Error Response (404):**
```json
{
  "code": "ASSET_NOT_FOUND",
  "message": "asset not found: invalid-asset-id"
}
```

## Batch Operations (Advanced)

For high-volume operations, you can process multiple transactions more efficiently.

### Batch Top-Up Multiple Users

```bash
# Process multiple top-ups efficiently
for i in {1..100}; do
  curl -X POST http://localhost:8080/api/v1/transactions \
    -H "Content-Type: application/json" \
    -d "{
      \"idempotency_key\": \"batch-topup-$i-$(date +%s)\",
      \"asset_id\": \"asset-gold-001\",
      \"account_id\": \"account-user-00$((i % 3 + 1))\",
      \"type\": \"topup\",
      \"amount\": 100
    }"
done
```

## Best Practices

### 1. Use Unique Idempotency Keys

**Good:**
```json
{
  "idempotency_key": "order-12345-user-001-2024-02-19T14:53:30Z"
}
```

**Bad:**
```json
{
  "idempotency_key": "transaction1"
}
```

### 2. Include Descriptive Information

**Good:**
```json
{
  "description": "Purchase Item #456 - Shadow Blade for Player user_001"
}
```

**Bad:**
```json
{
  "description": "purchase"
}
```

### 3. Handle Retries Gracefully

```bash
retry_transaction() {
  local max_attempts=3
  local attempt=1
  local idempotency_key=$1

  while [ $attempt -le $max_attempts ]; do
    response=$(curl -s -X POST http://localhost:8080/api/v1/transactions \
      -H "Content-Type: application/json" \
      -d "{\"idempotency_key\": \"$idempotency_key\", ...}")

    # Check if successful
    if echo $response | grep -q '"id"'; then
      echo $response
      return 0
    fi

    # Wait before retry (exponential backoff)
    sleep $((2 ** attempt))
    ((attempt++))
  done

  echo "Transaction failed after $max_attempts attempts"
  return 1
}
```

### 4. Check Balance Before Spending (Optional)

While the API prevents overspending, you may want to check balance first:

```bash
# Check balance
balance=$(curl -s http://localhost:8080/api/v1/accounts/account-user-001/assets/asset-gold-001/balance | jq '.amount')

# Only spend if sufficient
if [ $balance -ge 250 ]; then
  curl -X POST http://localhost:8080/api/v1/transactions \
    -H "Content-Type: application/json" \
    -d '{...}'
fi
```

### 5. Log Transaction IDs

Always save the transaction ID for audit purposes:

```bash
response=$(curl -s -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{...}')

transaction_id=$(echo $response | jq -r '.id')
echo "Transaction ID: $transaction_id" >> audit.log
```

## Testing with k6

Load test the API:

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';
import { randomString } from 'https://jslib.k6.io/k6-utils/1.0.0/index.js';

export let options = {
  vus: 50,        // 50 virtual users
  duration: '60s', // Run for 60 seconds
};

export default function() {
  const baseUrl = 'http://localhost:8080';
  const accountId = 'account-user-001';
  const assetId = 'asset-gold-001';
  const idempotencyKey = `test-${__VU}-${Date.now()}-${randomString(8)}`;

  // Create transaction
  let response = http.post(`${baseUrl}/api/v1/transactions`, JSON.stringify({
    idempotency_key: idempotencyKey,
    asset_id: assetId,
    account_id: accountId,
    type: 'spend',
    amount: 10,
  }), {
    headers: { 'Content-Type': 'application/json' },
  });

  check(response, {
    'transaction created': (r) => r.status === 201,
    'has transaction id': (r) => r.json('id') !== undefined,
  });

  // Get balance
  response = http.get(`${baseUrl}/api/v1/accounts/${accountId}/assets/${assetId}/balance`);
  check(response, {
    'balance retrieved': (r) => r.status === 200,
    'has amount': (r) => r.json('amount') !== undefined,
  });

  sleep(1);
}
```

Run with: `k6 run test.js`

---

**Documentation last updated**: February 2024
