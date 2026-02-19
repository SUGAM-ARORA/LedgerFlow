#!/bin/bash

# Seed script for LedgerFlow database
# This script initializes the database with default assets and accounts

set -e

# Configuration
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres}"
DB_NAME="${DB_NAME:-ledgerflow}"

echo "Seeding LedgerFlow database..."
echo "Host: $DB_HOST:$DB_PORT"
echo "Database: $DB_NAME"
echo ""

# Create seed SQL file
SEED_SQL=$(mktemp)
trap "rm -f $SEED_SQL" EXIT

cat > "$SEED_SQL" << 'EOF'
-- Seed data for LedgerFlow
-- This script initializes the database with default assets and accounts

-- Insert Assets (Currency Types)
INSERT INTO assets (id, code, name, description, created_at) VALUES
  ('asset-gold-001', 'GOLD', 'Gold Coins', 'In-game premium currency', CURRENT_TIMESTAMP),
  ('asset-diamond-001', 'DIAMOND', 'Diamonds', 'Premium rare currency', CURRENT_TIMESTAMP),
  ('asset-points-001', 'LOYALTY', 'Loyalty Points', 'Reward points for user engagement', CURRENT_TIMESTAMP)
ON CONFLICT (code) DO NOTHING;

-- Insert System Account (Treasury)
INSERT INTO accounts (id, user_id, account_type, account_name, created_at, updated_at) VALUES
  ('account-system-treasury', NULL, 'system', 'Treasury', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id, account_type) DO NOTHING;

-- Insert User Accounts
INSERT INTO accounts (id, user_id, account_type, account_name, created_at, updated_at) VALUES
  ('account-user-001', 'user-001', 'user', 'Alice''s Wallet', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('account-user-002', 'user-002', 'user', 'Bob''s Wallet', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  ('account-user-003', 'user-003', 'user', 'Charlie''s Wallet', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id, account_type) DO NOTHING;

-- Initialize Balances for System Account (Zero balances - treasury doesn't track initial balance)
INSERT INTO balances (id, account_id, asset_id, amount, version, updated_at) VALUES
  ('balance-treasury-gold', 'account-system-treasury', 'asset-gold-001', 1000000, 1, CURRENT_TIMESTAMP),
  ('balance-treasury-diamond', 'account-system-treasury', 'asset-diamond-001', 500000, 1, CURRENT_TIMESTAMP),
  ('balance-treasury-loyalty', 'account-system-treasury', 'asset-points-001', 100000, 1, CURRENT_TIMESTAMP)
ON CONFLICT (account_id, asset_id) DO NOTHING;

-- Initialize Balances for User Accounts with starting credits
INSERT INTO balances (id, account_id, asset_id, amount, version, updated_at) VALUES
  -- Alice's starting balance
  ('balance-user-001-gold', 'account-user-001', 'asset-gold-001', 1000, 1, CURRENT_TIMESTAMP),
  ('balance-user-001-diamond', 'account-user-001', 'asset-diamond-001', 100, 1, CURRENT_TIMESTAMP),
  ('balance-user-001-loyalty', 'account-user-001', 'asset-points-001', 500, 1, CURRENT_TIMESTAMP),
  
  -- Bob's starting balance
  ('balance-user-002-gold', 'account-user-002', 'asset-gold-001', 500, 1, CURRENT_TIMESTAMP),
  ('balance-user-002-diamond', 'account-user-002', 'asset-diamond-001', 50, 1, CURRENT_TIMESTAMP),
  ('balance-user-002-loyalty', 'account-user-002', 'asset-points-001', 250, 1, CURRENT_TIMESTAMP),
  
  -- Charlie's starting balance
  ('balance-user-003-gold', 'account-user-003', 'asset-gold-001', 2000, 1, CURRENT_TIMESTAMP),
  ('balance-user-003-diamond', 'account-user-003', 'asset-diamond-001', 200, 1, CURRENT_TIMESTAMP),
  ('balance-user-003-loyalty', 'account-user-003', 'asset-points-001', 1000, 1, CURRENT_TIMESTAMP)
ON CONFLICT (account_id, asset_id) DO NOTHING;

-- Insert initial ledger entries for opening balances
INSERT INTO ledger_entries (id, transaction_id, asset_id, from_account_id, to_account_id, amount, transaction_type, description, created_at) VALUES
  -- Alice's opening balances
  ('ledger-opening-user-001-gold', 'txn-opening-user-001', 'asset-gold-001', 'account-system-treasury', 'account-user-001', 1000, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-001-diamond', 'txn-opening-user-001', 'asset-diamond-001', 'account-system-treasury', 'account-user-001', 100, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-001-loyalty', 'txn-opening-user-001', 'asset-points-001', 'account-system-treasury', 'account-user-001', 500, 'bonus', 'Opening balance', CURRENT_TIMESTAMP),
  
  -- Bob's opening balances
  ('ledger-opening-user-002-gold', 'txn-opening-user-002', 'asset-gold-001', 'account-system-treasury', 'account-user-002', 500, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-002-diamond', 'txn-opening-user-002', 'asset-diamond-001', 'account-system-treasury', 'account-user-002', 50, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-002-loyalty', 'txn-opening-user-002', 'asset-points-001', 'account-system-treasury', 'account-user-002', 250, 'bonus', 'Opening balance', CURRENT_TIMESTAMP),
  
  -- Charlie's opening balances
  ('ledger-opening-user-003-gold', 'txn-opening-user-003', 'asset-gold-001', 'account-system-treasury', 'account-user-003', 2000, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-003-diamond', 'txn-opening-user-003', 'asset-diamond-001', 'account-system-treasury', 'account-user-003', 200, 'topup', 'Opening balance', CURRENT_TIMESTAMP),
  ('ledger-opening-user-003-loyalty', 'txn-opening-user-003', 'asset-points-001', 'account-system-treasury', 'account-user-003', 1000, 'bonus', 'Opening balance', CURRENT_TIMESTAMP)
ON CONFLICT (id) DO NOTHING;

SELECT 'Seed data inserted successfully!' as result;
EOF

# Execute seed SQL
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" < "$SEED_SQL"

echo ""
echo "Database seeding completed successfully!"
echo ""
echo "Summary:"
echo "- 3 Asset types created (Gold Coins, Diamonds, Loyalty Points)"
echo "- 1 System account created (Treasury)"
echo "- 3 User accounts created (Alice, Bob, Charlie)"
echo "- Initial balances distributed"
