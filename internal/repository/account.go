package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// AccountRepository handles account data access
type AccountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new account repository
func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// Create saves a new account
func (r *AccountRepository) Create(ctx context.Context, userID *string, accountType, accountName string) (*domain.Account, error) {
	account := &domain.Account{
		ID:          uuid.New().String(),
		UserID:      userID,
		AccountType: accountType,
		AccountName: accountName,
	}

	query := `
	INSERT INTO accounts (id, user_id, account_type, account_name, created_at, updated_at)
	VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	RETURNING created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query, account.ID, userID, accountType, accountName).
		Scan(&account.CreatedAt, &account.UpdatedAt)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to create account", err)
	}

	return account, nil
}

// GetByID retrieves an account by its ID
func (r *AccountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	query := `
	SELECT id, user_id, account_type, account_name, created_at, updated_at
	FROM accounts 
	WHERE id = $1
	`

	account := &domain.Account{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&account.ID, &account.UserID, &account.AccountType, &account.AccountName, &account.CreatedAt, &account.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAccountNotFound, fmt.Sprintf("account not found: %s", id), nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve account", err)
	}

	return account, nil
}

// GetByUserID retrieves a user account
func (r *AccountRepository) GetByUserID(ctx context.Context, userID string) (*domain.Account, error) {
	query := `
	SELECT id, user_id, account_type, account_name, created_at, updated_at
	FROM accounts 
	WHERE user_id = $1 AND account_type = 'user'
	`

	account := &domain.Account{}
	err := r.db.QueryRowContext(ctx, query, userID).
		Scan(&account.ID, &account.UserID, &account.AccountType, &account.AccountName, &account.CreatedAt, &account.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAccountNotFound, fmt.Sprintf("user account not found: %s", userID), nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve user account", err)
	}

	return account, nil
}

// GetSystemAccount retrieves the system (treasury) account
func (r *AccountRepository) GetSystemAccount(ctx context.Context) (*domain.Account, error) {
	query := `
	SELECT id, user_id, account_type, account_name, created_at, updated_at
	FROM accounts 
	WHERE account_type = 'system'
	LIMIT 1
	`

	account := &domain.Account{}
	err := r.db.QueryRowContext(ctx, query).
		Scan(&account.ID, &account.UserID, &account.AccountType, &account.AccountName, &account.CreatedAt, &account.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAccountNotFound, "system account not found", nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve system account", err)
	}

	return account, nil
}

// List retrieves all accounts
func (r *AccountRepository) List(ctx context.Context) ([]domain.Account, error) {
	query := `
	SELECT id, user_id, account_type, account_name, created_at, updated_at
	FROM accounts 
	ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list accounts", err)
	}
	defer rows.Close()

	var accounts []domain.Account
	for rows.Next() {
		var account domain.Account
		if err := rows.Scan(&account.ID, &account.UserID, &account.AccountType, &account.AccountName, &account.CreatedAt, &account.UpdatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan account", err)
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

// Update updates an account
func (r *AccountRepository) Update(ctx context.Context, account *domain.Account) error {
	account.UpdatedAt = time.Now()
	query := `
	UPDATE accounts 
	SET account_name = $1, updated_at = $2
	WHERE id = $3
	`

	result, err := r.db.ExecContext(ctx, query, account.AccountName, account.UpdatedAt, account.ID)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to update account", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to check update result", err)
	}

	if rows == 0 {
		return domain.NewCustomError(domain.ErrAccountNotFound, "account not found", nil)
	}

	return nil
}
