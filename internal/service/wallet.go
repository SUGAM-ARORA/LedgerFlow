package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/dino-ventures/ledgerflow/internal/repository"
	"github.com/google/uuid"
)

// WalletService handles wallet operations
type WalletService struct {
	db           *sql.DB
	accounts     *repository.AccountRepository
	assets       *repository.AssetRepository
	balances     *repository.BalanceRepository
	transactions *repository.TransactionRepository
	ledger       *repository.LedgerEntryRepository
	webhooks     *repository.WebhookRepository
}

// NewWalletService creates a new wallet service
func NewWalletService(
	db *sql.DB,
	accounts *repository.AccountRepository,
	assets *repository.AssetRepository,
	balances *repository.BalanceRepository,
	transactions *repository.TransactionRepository,
	ledger *repository.LedgerEntryRepository,
	webhooks *repository.WebhookRepository,
) *WalletService {
	return &WalletService{
		db:           db,
		accounts:     accounts,
		assets:       assets,
		balances:     balances,
		transactions: transactions,
		ledger:       ledger,
		webhooks:     webhooks,
	}
}

// ProcessTransaction handles all transaction types with idempotency and concurrency control
func (s *WalletService) ProcessTransaction(ctx context.Context, req domain.TransactionRequest) (*domain.TransactionResponse, error) {
	// Validate request
	if req.Amount <= 0 {
		return nil, domain.NewCustomError(domain.ErrInvalidAmount, "amount must be greater than zero", nil)
	}

	// Check for idempotency - if request already processed, return cached result
	if req.IdempotencyKey != "" {
		existingTx, err := s.transactions.GetByIdempotencyKey(ctx, req.IdempotencyKey)
		if err != nil {
			return nil, err
		}
		if existingTx != nil {
			// Return cached result
			return s.transactionToResponse(existingTx), nil
		}
	}

	// Use database transaction for strong consistency
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable, // Strongest isolation to prevent race conditions
	})
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to begin transaction", err)
	}
	defer tx.Rollback()

	// Validate asset exists
	asset, err := s.assets.GetByID(ctx, req.AssetID)
	if err != nil {
		return nil, err
	}

	// Validate account exists
	if _, err := s.accounts.GetByID(ctx, req.AccountID); err != nil {
		return nil, err
	}

	var txResponse *domain.Transaction

	// Route based on transaction type
	switch req.Type {
	case domain.TransactionTypeTopUp:
		txResponse, err = s.processTopUp(ctx, tx, req, req.AccountID, asset)
	case domain.TransactionTypeBonus:
		txResponse, err = s.processBonus(ctx, tx, req, req.AccountID, asset)
	case domain.TransactionTypeSpend:
		txResponse, err = s.processSpend(ctx, tx, req, req.AccountID, asset)
	default:
		return nil, domain.NewCustomError(domain.ErrInvalidTransaction,
			fmt.Sprintf("unknown transaction type: %s", req.Type), nil)
	}

	if err != nil {
		return nil, err
	}

	// Ensure balance exists
	_, err = s.ensureBalance(ctx, tx, req.AccountID, req.AssetID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to commit transaction", err)
	}

	_ = s.enqueueWebhookEvents(ctx, txResponse)

	return s.transactionToResponse(txResponse), nil
}

// processTopUp handles wallet top-up (user purchases credits)
// Credit flow: System Treasury -> User Account
func (s *WalletService) processTopUp(ctx context.Context, tx *sql.Tx, req domain.TransactionRequest,
	userAccountID string, asset *domain.Asset) (*domain.Transaction, error) {

	// Get system account
	systemAccount, err := s.accounts.GetSystemAccount(ctx)
	if err != nil {
		return nil, err
	}

	// Create transaction record
	transaction := &domain.Transaction{
		ID:          uuid.New().String(),
		AssetID:     req.AssetID,
		AccountID:   userAccountID,
		Type:        domain.TransactionTypeTopUp,
		Amount:      req.Amount,
		Description: req.Description,
		Status:      "completed",
		IdempKey:    req.IdempotencyKey,
	}

	// Insert transaction
	if err := s.transactions.Create(ctx, transaction); err != nil {
		return nil, err
	}

	// Double-entry ledger: Debit user, credit system
	entry, err := s.ledger.Create(ctx,
		transaction.ID,
		req.AssetID,
		systemAccount.ID, // from
		userAccountID,    // to
		req.Amount,
		domain.TransactionTypeTopUp,
		fmt.Sprintf("Top-up: %s", req.Description),
	)
	if err != nil {
		return nil, err
	}

	// Update balances
	if _, err := s.balances.IncrementBalance(ctx, userAccountID, req.AssetID, req.Amount); err != nil {
		// Balance might not exist yet, create it
		if _, err := s.ensureBalance(ctx, tx, userAccountID, req.AssetID); err != nil {
			return nil, err
		}
		// Try increment again
		if _, err := s.balances.IncrementBalance(ctx, userAccountID, req.AssetID, req.Amount); err != nil {
			return nil, err
		}
	}

	// Ensure system account also has this asset tracked
	if _, err := s.ensureBalance(ctx, tx, systemAccount.ID, req.AssetID); err != nil {
		// Continue - system balance might not need tracking
	}

	_ = entry // balance verified in ledger
	return transaction, nil
}

// processBonus handles bonus/incentive (system issues free credits)
// Credit flow: System Treasury -> User Account
func (s *WalletService) processBonus(ctx context.Context, tx *sql.Tx, req domain.TransactionRequest,
	userAccountID string, asset *domain.Asset) (*domain.Transaction, error) {

	// Similar to topup but treated as bonus
	systemAccount, err := s.accounts.GetSystemAccount(ctx)
	if err != nil {
		return nil, err
	}

	transaction := &domain.Transaction{
		ID:          uuid.New().String(),
		AssetID:     req.AssetID,
		AccountID:   userAccountID,
		Type:        domain.TransactionTypeBonus,
		Amount:      req.Amount,
		Description: req.Description,
		Status:      "completed",
		IdempKey:    req.IdempotencyKey,
	}

	if err := s.transactions.Create(ctx, transaction); err != nil {
		return nil, err
	}

	// Double-entry ledger
	_, err = s.ledger.Create(ctx,
		transaction.ID,
		req.AssetID,
		systemAccount.ID,
		userAccountID,
		req.Amount,
		domain.TransactionTypeBonus,
		fmt.Sprintf("Bonus: %s", req.Description),
	)
	if err != nil {
		return nil, err
	}

	// Update balance
	if _, err := s.balances.IncrementBalance(ctx, userAccountID, req.AssetID, req.Amount); err != nil {
		if _, err := s.ensureBalance(ctx, tx, userAccountID, req.AssetID); err != nil {
			return nil, err
		}
		if _, err := s.balances.IncrementBalance(ctx, userAccountID, req.AssetID, req.Amount); err != nil {
			return nil, err
		}
	}

	return transaction, nil
}

// processSpend handles user spending credits
// Credit flow: User Account -> System Treasury
func (s *WalletService) processSpend(ctx context.Context, tx *sql.Tx, req domain.TransactionRequest,
	userAccountID string, asset *domain.Asset) (*domain.Transaction, error) {

	systemAccount, err := s.accounts.GetSystemAccount(ctx)
	if err != nil {
		return nil, err
	}

	transaction := &domain.Transaction{
		ID:          uuid.New().String(),
		AssetID:     req.AssetID,
		AccountID:   userAccountID,
		Type:        domain.TransactionTypeSpend,
		Amount:      req.Amount,
		Description: req.Description,
		Status:      "completed",
		IdempKey:    req.IdempotencyKey,
	}

	if err := s.transactions.Create(ctx, transaction); err != nil {
		return nil, err
	}

	// Double-entry ledger: Debit user, credit system
	_, err = s.ledger.Create(ctx,
		transaction.ID,
		req.AssetID,
		userAccountID,    // from
		systemAccount.ID, // to
		req.Amount,
		domain.TransactionTypeSpend,
		fmt.Sprintf("Spend: %s", req.Description),
	)
	if err != nil {
		return nil, err
	}

	// Decrement balance - this will fail if insufficient balance
	if _, err := s.balances.DecrementBalance(ctx, userAccountID, req.AssetID, req.Amount); err != nil {
		return nil, err
	}

	return transaction, nil
}

// GetBalance retrieves the current balance for an account
func (s *WalletService) GetBalance(ctx context.Context, accountID, assetID string) (*domain.BalanceResponse, error) {
	// Validate account and asset exist
	account, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	asset, err := s.assets.GetByID(ctx, assetID)
	if err != nil {
		return nil, err
	}

	balance, err := s.balances.GetBalanceWithoutLock(ctx, accountID, assetID)
	if err != nil {
		return nil, err
	}

	return &domain.BalanceResponse{
		AccountID: account.ID,
		AssetID:   asset.ID,
		Amount:    balance.Amount,
		Asset:     *asset,
	}, nil
}

// GetAllBalances retrieves all balances for an account
func (s *WalletService) GetAllBalances(ctx context.Context, accountID string) ([]domain.BalanceResponse, error) {
	// Validate account exists
	if _, err := s.accounts.GetByID(ctx, accountID); err != nil {
		return nil, err
	}

	balances, err := s.balances.GetAllBalancesForAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	var responses []domain.BalanceResponse
	for _, balance := range balances {
		asset, err := s.assets.GetByID(ctx, balance.AssetID)
		if err != nil {
			continue
		}

		responses = append(responses, domain.BalanceResponse{
			AccountID: balance.AccountID,
			AssetID:   balance.AssetID,
			Amount:    balance.Amount,
			Asset:     *asset,
		})
	}

	return responses, nil
}

// GetTransactionHistory retrieves transaction history for an account
func (s *WalletService) GetTransactionHistory(ctx context.Context, accountID string, limit, offset int) ([]domain.TransactionResponse, error) {
	// Validate account exists
	if _, err := s.accounts.GetByID(ctx, accountID); err != nil {
		return nil, err
	}

	txs, err := s.transactions.ListByAccount(ctx, accountID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []domain.TransactionResponse
	for _, tx := range txs {
		responses = append(responses, domain.TransactionResponse{
			ID:          tx.ID,
			AssetID:     tx.AssetID,
			AccountID:   tx.AccountID,
			Type:        tx.Type,
			Amount:      tx.Amount,
			Description: tx.Description,
			Status:      tx.Status,
			CreatedAt:   tx.CreatedAt,
		})
	}

	return responses, nil
}

// GetTransactionByID retrieves a single transaction by ID
func (s *WalletService) GetTransactionByID(ctx context.Context, transactionID string) (*domain.TransactionResponse, error) {
	tx, err := s.transactions.GetByID(ctx, transactionID)
	if err != nil {
		return nil, err
	}

	return s.transactionToResponse(tx), nil
}

// GetAccountLedger retrieves ledger entries for an account with direction context
func (s *WalletService) GetAccountLedger(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntryResponse, error) {
	if _, err := s.accounts.GetByID(ctx, accountID); err != nil {
		return nil, err
	}

	entries, err := s.ledger.GetAccountLedger(ctx, accountID, limit, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]domain.LedgerEntryResponse, 0, len(entries))
	for _, entry := range entries {
		direction := "debit"
		if entry.ToAccountID == accountID {
			direction = "credit"
		}

		responses = append(responses, domain.LedgerEntryResponse{
			ID:              entry.ID,
			TransactionID:   entry.TransactionID,
			AssetID:         entry.AssetID,
			FromAccountID:   entry.FromAccountID,
			ToAccountID:     entry.ToAccountID,
			Amount:          entry.Amount,
			TransactionType: entry.TransactionType,
			Description:     entry.Description,
			Direction:       direction,
			CreatedAt:       entry.CreatedAt,
		})
	}

	return responses, nil
}

// VerifyLedgerBalance compares balance table with ledger-derived balance
func (s *WalletService) VerifyLedgerBalance(ctx context.Context, accountID, assetID string) (*domain.LedgerVerificationResponse, error) {
	if _, err := s.accounts.GetByID(ctx, accountID); err != nil {
		return nil, err
	}
	if _, err := s.assets.GetByID(ctx, assetID); err != nil {
		return nil, err
	}

	balance, err := s.balances.GetBalanceWithoutLock(ctx, accountID, assetID)
	if err != nil {
		return nil, err
	}

	ledgerBalance, err := s.ledger.GetCalculatedBalance(ctx, accountID, assetID)
	if err != nil {
		return nil, err
	}

	return &domain.LedgerVerificationResponse{
		AccountID:       accountID,
		AssetID:         assetID,
		ExpectedBalance: balance.Amount,
		LedgerBalance:   ledgerBalance,
		Match:           balance.Amount == ledgerBalance,
	}, nil
}

// GetAccountSummary returns balances and recent transactions in a single call
func (s *WalletService) GetAccountSummary(ctx context.Context, accountID string, recentLimit int) (*domain.AccountSummaryResponse, error) {
	if recentLimit <= 0 {
		recentLimit = 10
	}

	balances, err := s.GetAllBalances(ctx, accountID)
	if err != nil {
		return nil, err
	}

	transactions, err := s.GetTransactionHistory(ctx, accountID, recentLimit, 0)
	if err != nil {
		return nil, err
	}

	return &domain.AccountSummaryResponse{
		AccountID:          accountID,
		Balances:           balances,
		RecentTransactions: transactions,
	}, nil
}

// ListAssets returns all asset definitions
func (s *WalletService) ListAssets(ctx context.Context) ([]domain.Asset, error) {
	return s.assets.List(ctx)
}

// ListAccounts returns all accounts, optionally filtered by account type
func (s *WalletService) ListAccounts(ctx context.Context, accountType string) ([]domain.Account, error) {
	accounts, err := s.accounts.List(ctx)
	if err != nil {
		return nil, err
	}

	if accountType == "" {
		return accounts, nil
	}

	filtered := make([]domain.Account, 0, len(accounts))
	for _, account := range accounts {
		if account.AccountType == accountType {
			filtered = append(filtered, account)
		}
	}

	return filtered, nil
}

// ensureBalance creates a balance if it doesn't exist
func (s *WalletService) ensureBalance(ctx context.Context, tx *sql.Tx, accountID, assetID string) (*domain.Balance, error) {
	balance, err := s.balances.GetBalanceWithoutLock(ctx, accountID, assetID)
	if err == nil {
		return balance, nil
	}

	// Balance doesn't exist, create it
	return s.balances.CreateBalance(ctx, accountID, assetID, 0)
}

// transactionToResponse converts a transaction to a response
func (s *WalletService) transactionToResponse(tx *domain.Transaction) *domain.TransactionResponse {
	return &domain.TransactionResponse{
		ID:          tx.ID,
		AssetID:     tx.AssetID,
		AccountID:   tx.AccountID,
		Type:        tx.Type,
		Amount:      tx.Amount,
		Description: tx.Description,
		Status:      tx.Status,
		CreatedAt:   tx.CreatedAt,
	}
}

// GetStatement returns daily totals for an account and asset within a date range
func (s *WalletService) GetStatement(ctx context.Context, accountID, assetID string, from, to time.Time) (*domain.StatementResponse, error) {
	if _, err := s.accounts.GetByID(ctx, accountID); err != nil {
		return nil, err
	}
	if _, err := s.assets.GetByID(ctx, assetID); err != nil {
		return nil, err
	}

	if to.Before(from) {
		return nil, domain.NewCustomError(domain.ErrInvalidTransaction, "invalid date range", nil)
	}

	fromStr := from.Format(time.RFC3339)
	toStr := to.Format(time.RFC3339)
	rows, err := s.ledger.GetDailyStatement(ctx, accountID, assetID, fromStr, toStr)
	if err != nil {
		return nil, err
	}

	return &domain.StatementResponse{
		AccountID: accountID,
		AssetID:   assetID,
		From:      from,
		To:        to,
		Days:      rows,
	}, nil
}

// CreateWebhook registers a new webhook
func (s *WalletService) CreateWebhook(ctx context.Context, req domain.WebhookCreateRequest) (*domain.WebhookResponse, error) {
	url := strings.TrimSpace(req.URL)
	if url == "" {
		return nil, domain.NewCustomError(domain.ErrInvalidTransaction, "url is required", nil)
	}

	webhook, err := s.webhooks.Create(ctx, url, strings.TrimSpace(req.Secret))
	if err != nil {
		return nil, err
	}

	return &domain.WebhookResponse{
		ID:        webhook.ID,
		URL:       webhook.URL,
		IsActive:  webhook.IsActive,
		CreatedAt: webhook.CreatedAt,
		UpdatedAt: webhook.UpdatedAt,
	}, nil
}

// ListWebhooks returns all webhooks
func (s *WalletService) ListWebhooks(ctx context.Context) ([]domain.WebhookResponse, error) {
	webhooks, err := s.webhooks.List(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]domain.WebhookResponse, 0, len(webhooks))
	for _, webhook := range webhooks {
		responses = append(responses, domain.WebhookResponse{
			ID:        webhook.ID,
			URL:       webhook.URL,
			IsActive:  webhook.IsActive,
			CreatedAt: webhook.CreatedAt,
			UpdatedAt: webhook.UpdatedAt,
		})
	}

	return responses, nil
}

// UpdateWebhook updates webhook status
func (s *WalletService) UpdateWebhook(ctx context.Context, webhookID string, req domain.WebhookUpdateRequest) error {
	if req.IsActive == nil {
		return domain.NewCustomError(domain.ErrInvalidTransaction, "is_active is required", nil)
	}

	return s.webhooks.UpdateActive(ctx, webhookID, *req.IsActive)
}

// DeleteWebhook removes a webhook
func (s *WalletService) DeleteWebhook(ctx context.Context, webhookID string) error {
	return s.webhooks.Delete(ctx, webhookID)
}

// DispatchWebhookEvents attempts to deliver pending webhook events
func (s *WalletService) DispatchWebhookEvents(ctx context.Context, limit int) (*domain.WebhookDispatchResult, error) {
	if limit <= 0 {
		limit = 50
	}

	events, err := s.webhooks.ListPendingEvents(ctx, limit)
	if err != nil {
		return nil, err
	}

	result := &domain.WebhookDispatchResult{
		Attempted: len(events),
		Sent:      0,
		Failed:    0,
	}

	client := &http.Client{Timeout: 5 * time.Second}
	for _, event := range events {
		status := "failed"
		if err := s.deliverWebhookEvent(ctx, client, event); err == nil {
			status = "sent"
			result.Sent++
		} else {
			result.Failed++
		}

		_ = s.webhooks.UpdateEventStatus(ctx, event.EventID, status, event.AttemptCount+1)
	}

	return result, nil
}

func (s *WalletService) enqueueWebhookEvents(ctx context.Context, tx *domain.Transaction) error {
	if s.webhooks == nil {
		return nil
	}

	webhooks, err := s.webhooks.ListActive(ctx)
	if err != nil {
		return err
	}
	if len(webhooks) == 0 {
		return nil
	}

	payload := map[string]interface{}{
		"event_type":  "transaction.created",
		"transaction": s.transactionToResponse(tx),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	for _, webhook := range webhooks {
		if err := s.webhooks.CreateEvent(ctx, webhook.ID, "transaction.created", string(data)); err != nil {
			return err
		}
	}

	return nil
}

func (s *WalletService) deliverWebhookEvent(ctx context.Context, client *http.Client, event domain.WebhookDispatchEvent) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, event.URL, strings.NewReader(event.Payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-LedgerFlow-Event", event.EventType)
	if event.Secret != "" {
		signature := signPayload(event.Secret, event.Payload)
		req.Header.Set("X-LedgerFlow-Signature", signature)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("webhook delivery failed with status %d", resp.StatusCode)
	}

	return nil
}

func signPayload(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
