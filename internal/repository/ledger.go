package repository

import (
	"context"
	"database/sql"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// LedgerEntryRepository handles ledger entry data access (double-entry accounting)
type LedgerEntryRepository struct {
	db *sql.DB
}

// NewLedgerEntryRepository creates a new ledger entry repository
func NewLedgerEntryRepository(db *sql.DB) *LedgerEntryRepository {
	return &LedgerEntryRepository{db: db}
}

// Create saves a new ledger entry (both debit and credit)
func (r *LedgerEntryRepository) Create(ctx context.Context, transactionID, assetID, fromAccountID, toAccountID string,
	amount int64, txType domain.TransactionType, description string) (*domain.LedgerEntry, error) {

	entry := &domain.LedgerEntry{
		ID:              uuid.New().String(),
		TransactionID:   transactionID,
		AssetID:         assetID,
		FromAccountID:   fromAccountID,
		ToAccountID:     toAccountID,
		Amount:          amount,
		TransactionType: txType,
		Description:     description,
	}

	query := `
	INSERT INTO ledger_entries (id, transaction_id, asset_id, from_account_id, to_account_id, amount, transaction_type, description, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP)
	RETURNING created_at
	`

	err := r.db.QueryRowContext(ctx, query,
		entry.ID, transactionID, assetID, fromAccountID, toAccountID, amount, string(txType), description).
		Scan(&entry.CreatedAt)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to create ledger entry", err)
	}

	return entry, nil
}

// GetByTransactionID retrieves ledger entries for a transaction
func (r *LedgerEntryRepository) GetByTransactionID(ctx context.Context, transactionID string) ([]domain.LedgerEntry, error) {
	query := `
	SELECT id, transaction_id, asset_id, from_account_id, to_account_id, amount, transaction_type, description, created_at
	FROM ledger_entries
	WHERE transaction_id = $1
	ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, transactionID)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve ledger entries", err)
	}
	defer rows.Close()

	var entries []domain.LedgerEntry
	for rows.Next() {
		var entry domain.LedgerEntry
		if err := rows.Scan(&entry.ID, &entry.TransactionID, &entry.AssetID, &entry.FromAccountID, &entry.ToAccountID,
			&entry.Amount, &entry.TransactionType, &entry.Description, &entry.CreatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan ledger entry", err)
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// GetAccountLedger retrieves ledger entries for an account (both as source and destination)
func (r *LedgerEntryRepository) GetAccountLedger(ctx context.Context, accountID string, limit int, offset int) ([]domain.LedgerEntry, error) {
	query := `
	SELECT id, transaction_id, asset_id, from_account_id, to_account_id, amount, transaction_type, description, created_at
	FROM ledger_entries
	WHERE from_account_id = $1 OR to_account_id = $1
	ORDER BY created_at DESC
	LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve account ledger", err)
	}
	defer rows.Close()

	var entries []domain.LedgerEntry
	for rows.Next() {
		var entry domain.LedgerEntry
		if err := rows.Scan(&entry.ID, &entry.TransactionID, &entry.AssetID, &entry.FromAccountID, &entry.ToAccountID,
			&entry.Amount, &entry.TransactionType, &entry.Description, &entry.CreatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan ledger entry", err)
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// GetCalculatedBalance calculates the balance from ledger entries
func (r *LedgerEntryRepository) GetCalculatedBalance(ctx context.Context, accountID, assetID string) (int64, error) {
	query := `
	SELECT COALESCE(SUM(CASE WHEN to_account_id = $1 THEN amount ELSE -amount END), 0)
	FROM ledger_entries
	WHERE asset_id = $2 AND (from_account_id = $1 OR to_account_id = $1)
	`

	var calculatedBalance int64
	err := r.db.QueryRowContext(ctx, query, accountID, assetID).Scan(&calculatedBalance)
	if err != nil && err != sql.ErrNoRows {
		return 0, domain.NewCustomError(domain.ErrDatabaseError, "failed to calculate ledger balance", err)
	}

	return calculatedBalance, nil
}

// VerifyBalance verifies that balance is consistent with ledger entries
func (r *LedgerEntryRepository) VerifyBalance(ctx context.Context, accountID, assetID string, expectedBalance int64) (bool, error) {
	calculatedBalance, err := r.GetCalculatedBalance(ctx, accountID, assetID)
	if err != nil {
		return false, err
	}

	return calculatedBalance == expectedBalance, nil
}

// GetDailyStatement returns daily credit/debit totals for an account and asset
func (r *LedgerEntryRepository) GetDailyStatement(ctx context.Context, accountID, assetID string, from, to string) ([]domain.StatementDay, error) {
	query := `
	SELECT DATE(created_at) AS day,
		COALESCE(SUM(CASE WHEN to_account_id = $1 THEN amount ELSE 0 END), 0) AS credit,
		COALESCE(SUM(CASE WHEN from_account_id = $1 THEN amount ELSE 0 END), 0) AS debit
	FROM ledger_entries
	WHERE asset_id = $2
		AND (from_account_id = $1 OR to_account_id = $1)
		AND created_at >= $3
		AND created_at < $4
	GROUP BY day
	ORDER BY day ASC
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, assetID, from, to)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve statement", err)
	}
	defer rows.Close()

	var days []domain.StatementDay
	for rows.Next() {
		var day domain.StatementDay
		if err := rows.Scan(&day.Date, &day.Credit, &day.Debit); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan statement row", err)
		}
		day.Net = day.Credit - day.Debit
		days = append(days, day)
	}

	return days, nil
}
