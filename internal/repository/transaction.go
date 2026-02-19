package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dino-ventures/ledgerflow/internal/domain"
)

// TransactionRepository handles transaction data access
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create saves a new transaction
func (r *TransactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	query := `
	INSERT INTO transactions (id, asset_id, account_id, type, amount, description, status, idempotency_key, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	RETURNING created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx, query,
		tx.ID, tx.AssetID, tx.AccountID, string(tx.Type), tx.Amount, tx.Description, tx.Status, tx.IdempKey,
	).Scan(&tx.CreatedAt, &tx.UpdatedAt)

	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to create transaction", err)
	}

	return nil
}

// GetByID retrieves a transaction by ID
func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	query := `
	SELECT id, asset_id, account_id, type, amount, description, status, idempotency_key, created_at, updated_at
	FROM transactions
	WHERE id = $1
	`

	tx := &domain.Transaction{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&tx.ID, &tx.AssetID, &tx.AccountID, &tx.Type, &tx.Amount, &tx.Description, &tx.Status, &tx.IdempKey, &tx.CreatedAt, &tx.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrTransactionFailed, fmt.Sprintf("transaction not found: %s", id), nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve transaction", err)
	}

	return tx, nil
}

// GetByIdempotencyKey retrieves a transaction by idempotency key
func (r *TransactionRepository) GetByIdempotencyKey(ctx context.Context, idempKey string) (*domain.Transaction, error) {
	query := `
	SELECT id, asset_id, account_id, type, amount, description, status, idempotency_key, created_at, updated_at
	FROM transactions
	WHERE idempotency_key = $1
	LIMIT 1
	`

	tx := &domain.Transaction{}
	err := r.db.QueryRowContext(ctx, query, idempKey).
		Scan(&tx.ID, &tx.AssetID, &tx.AccountID, &tx.Type, &tx.Amount, &tx.Description, &tx.Status, &tx.IdempKey, &tx.CreatedAt, &tx.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil // Not found is not an error for idempotency
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve transaction", err)
	}

	return tx, nil
}

// UpdateStatus updates transaction status
func (r *TransactionRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	query := `
	UPDATE transactions
	SET status = $1, updated_at = CURRENT_TIMESTAMP
	WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to update transaction status", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to check update result", err)
	}

	if rows == 0 {
		return domain.NewCustomError(domain.ErrTransactionFailed, "transaction not found", nil)
	}

	return nil
}

// ListByAccount retrieves transactions for an account
func (r *TransactionRepository) ListByAccount(ctx context.Context, accountID string, limit int, offset int) ([]domain.Transaction, error) {
	query := `
	SELECT id, asset_id, account_id, type, amount, description, status, idempotency_key, created_at, updated_at
	FROM transactions
	WHERE account_id = $1
	ORDER BY created_at DESC
	LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list transactions", err)
	}
	defer rows.Close()

	var transactions []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		if err := rows.Scan(&tx.ID, &tx.AssetID, &tx.AccountID, &tx.Type, &tx.Amount, &tx.Description, &tx.Status, &tx.IdempKey, &tx.CreatedAt, &tx.UpdatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan transaction", err)
		}
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

// GetTransactionCount returns total transaction count for an account
func (r *TransactionRepository) GetTransactionCount(ctx context.Context, accountID string) (int, error) {
	query := `SELECT COUNT(*) FROM transactions WHERE account_id = $1`

	var count int
	err := r.db.QueryRowContext(ctx, query, accountID).Scan(&count)
	if err != nil {
		return 0, domain.NewCustomError(domain.ErrDatabaseError, "failed to get transaction count", err)
	}

	return count, nil
}
