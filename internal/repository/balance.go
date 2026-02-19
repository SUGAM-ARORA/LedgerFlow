package repository

import (
	"context"
	"database/sql"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// BalanceRepository handles balance data access with optimistic locking
type BalanceRepository struct {
	db *sql.DB
}

// NewBalanceRepository creates a new balance repository
func NewBalanceRepository(db *sql.DB) *BalanceRepository {
	return &BalanceRepository{db: db}
}

// GetBalance retrieves the balance for an account in a specific asset
// Uses row-level locking to prevent race conditions
func (r *BalanceRepository) GetBalance(ctx context.Context, accountID, assetID string) (*domain.Balance, error) {
	query := `
	SELECT id, account_id, asset_id, amount, version, updated_at
	FROM balances
	WHERE account_id = $1 AND asset_id = $2
	FOR UPDATE
	`

	balance := &domain.Balance{}
	err := r.db.QueryRowContext(ctx, query, accountID, assetID).
		Scan(&balance.ID, &balance.AccountID, &balance.AssetID, &balance.Amount, &balance.Version, &balance.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAccountNotFound, "balance not found", nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve balance", err)
	}

	return balance, nil
}

// GetBalanceWithoutLock retrieves balance without locking (read-only)
func (r *BalanceRepository) GetBalanceWithoutLock(ctx context.Context, accountID, assetID string) (*domain.Balance, error) {
	query := `
	SELECT id, account_id, asset_id, amount, version, updated_at
	FROM balances
	WHERE account_id = $1 AND asset_id = $2
	`

	balance := &domain.Balance{}
	err := r.db.QueryRowContext(ctx, query, accountID, assetID).
		Scan(&balance.ID, &balance.AccountID, &balance.AssetID, &balance.Amount, &balance.Version, &balance.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAccountNotFound, "balance not found", nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve balance", err)
	}

	return balance, nil
}

// CreateBalance initializes a balance for an account
func (r *BalanceRepository) CreateBalance(ctx context.Context, accountID, assetID string, amount int64) (*domain.Balance, error) {
	balance := &domain.Balance{
		ID:        uuid.New().String(),
		AccountID: accountID,
		AssetID:   assetID,
		Amount:    amount,
		Version:   1,
	}

	query := `
	INSERT INTO balances (id, account_id, asset_id, amount, version, updated_at)
	VALUES ($1, $2, $3, $4, 1, CURRENT_TIMESTAMP)
	RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query, balance.ID, accountID, assetID, amount).Scan(&balance.UpdatedAt)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to create balance", err)
	}

	return balance, nil
}

// UpdateBalance updates a balance with optimistic locking
// Returns true if successful, false if version mismatch
func (r *BalanceRepository) UpdateBalance(ctx context.Context, balance *domain.Balance) (bool, error) {
	query := `
	UPDATE balances
	SET amount = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP
	WHERE id = $2 AND version = $3
	`

	result, err := r.db.ExecContext(ctx, query, balance.Amount, balance.ID, balance.Version)
	if err != nil {
		return false, domain.NewCustomError(domain.ErrDatabaseError, "failed to update balance", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, domain.NewCustomError(domain.ErrDatabaseError, "failed to check update result", err)
	}

	// If no rows were affected, version mismatch occurred
	return rows > 0, nil
}

// IncrementBalance increases the balance atomically
func (r *BalanceRepository) IncrementBalance(ctx context.Context, accountID, assetID string, amount int64) (int64, error) {
	query := `
	UPDATE balances
	SET amount = amount + $1, version = version + 1, updated_at = CURRENT_TIMESTAMP
	WHERE account_id = $2 AND asset_id = $3
	RETURNING amount
	`

	var newAmount int64
	err := r.db.QueryRowContext(ctx, query, amount, accountID, assetID).Scan(&newAmount)
	if err == sql.ErrNoRows {
		return 0, domain.NewCustomError(domain.ErrAccountNotFound, "balance not found", nil)
	}
	if err != nil {
		return 0, domain.NewCustomError(domain.ErrDatabaseError, "failed to increment balance", err)
	}

	return newAmount, nil
}

// DecrementBalance decreases the balance atomically with insufficient balance check
func (r *BalanceRepository) DecrementBalance(ctx context.Context, accountID, assetID string, amount int64) (int64, error) {
	query := `
	UPDATE balances
	SET amount = amount - $1, version = version + 1, updated_at = CURRENT_TIMESTAMP
	WHERE account_id = $2 AND asset_id = $3 AND amount >= $1
	RETURNING amount
	`

	var newAmount int64
	err := r.db.QueryRowContext(ctx, query, amount, accountID, assetID).Scan(&newAmount)
	if err == sql.ErrNoRows {
		return 0, domain.NewCustomError(domain.ErrInsufficientBalance, "insufficient balance", nil)
	}
	if err != nil {
		return 0, domain.NewCustomError(domain.ErrDatabaseError, "failed to decrement balance", err)
	}

	return newAmount, nil
}

// GetAllBalancesForAccount retrieves all balances for an account
func (r *BalanceRepository) GetAllBalancesForAccount(ctx context.Context, accountID string) ([]domain.Balance, error) {
	query := `
	SELECT id, account_id, asset_id, amount, version, updated_at
	FROM balances
	WHERE account_id = $1
	ORDER BY updated_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list balances", err)
	}
	defer rows.Close()

	var balances []domain.Balance
	for rows.Next() {
		var balance domain.Balance
		if err := rows.Scan(&balance.ID, &balance.AccountID, &balance.AssetID, &balance.Amount, &balance.Version, &balance.UpdatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan balance", err)
		}
		balances = append(balances, balance)
	}

	return balances, nil
}
