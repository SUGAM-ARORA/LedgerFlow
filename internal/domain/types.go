package domain

import "time"

// TransactionType defines the type of transaction
type TransactionType string

const (
	TransactionTypeTopUp  TransactionType = "topup"      // User purchases credits
	TransactionTypeBonus  TransactionType = "bonus"      // System issues free credits
	TransactionTypeSpend  TransactionType = "spend"      // User spends credits
	TransactionTypeAdjust TransactionType = "adjustment" // Internal adjustment
)

// Account represents a user or system wallet
type Account struct {
	ID          string    `json:"id"`
	UserID      *string   `json:"user_id"`      // null for system accounts
	AccountType string    `json:"account_type"` // "user" or "system"
	AccountName string    `json:"account_name"` // e.g., "Treasury"
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Asset represents a currency type (Gold Coins, Diamonds, etc.)
type Asset struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"` // e.g., "GOLD", "DIAMOND"
	Name        string    `json:"name"` // e.g., "Gold Coins"
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Balance represents the current balance of an account in a specific asset
type Balance struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	AssetID   string    `json:"asset_id"`
	Amount    int64     `json:"amount"` // in smallest unit (cents equivalent)
	Version   int64     `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LedgerEntry represents a double-entry ledger transaction
type LedgerEntry struct {
	ID              string          `json:"id"`
	TransactionID   string          `json:"transaction_id"`
	AssetID         string          `json:"asset_id"`
	FromAccountID   string          `json:"from_account_id"`
	ToAccountID     string          `json:"to_account_id"`
	Amount          int64           `json:"amount"`
	TransactionType TransactionType `json:"transaction_type"`
	Description     string          `json:"description"`
	CreatedAt       time.Time       `json:"created_at"`
}

// Transaction represents a wallet transaction
type Transaction struct {
	ID          string          `json:"id"`
	AssetID     string          `json:"asset_id"`
	AccountID   string          `json:"account_id"`
	Type        TransactionType `json:"type"`
	Amount      int64           `json:"amount"`
	Description string          `json:"description"`
	Status      string          `json:"status"` // "pending", "completed", "failed"
	IdempKey    string          `json:"idempotency_key"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// TransactionRequest represents an incoming transaction request
type TransactionRequest struct {
	IdempotencyKey string          `json:"idempotency_key"`
	AssetID        string          `json:"asset_id"`
	AccountID      string          `json:"account_id"`
	Type           TransactionType `json:"type"`
	Amount         int64           `json:"amount"`
	Description    string          `json:"description"`
}

// BalanceResponse represents balance information
type BalanceResponse struct {
	AccountID string `json:"account_id"`
	AssetID   string `json:"asset_id"`
	Amount    int64  `json:"amount"`
	Asset     Asset  `json:"asset"`
}

// TransactionResponse represents a transaction response
type TransactionResponse struct {
	ID          string          `json:"id"`
	AssetID     string          `json:"asset_id"`
	AccountID   string          `json:"account_id"`
	Type        TransactionType `json:"type"`
	Amount      int64           `json:"amount"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
}

// LedgerEntryResponse represents a ledger entry with direction context
type LedgerEntryResponse struct {
	ID              string          `json:"id"`
	TransactionID   string          `json:"transaction_id"`
	AssetID         string          `json:"asset_id"`
	FromAccountID   string          `json:"from_account_id"`
	ToAccountID     string          `json:"to_account_id"`
	Amount          int64           `json:"amount"`
	TransactionType TransactionType `json:"transaction_type"`
	Description     string          `json:"description"`
	Direction       string          `json:"direction"` // "debit" or "credit" relative to account
	CreatedAt       time.Time       `json:"created_at"`
}

// LedgerVerificationResponse represents a ledger balance verification result
type LedgerVerificationResponse struct {
	AccountID       string `json:"account_id"`
	AssetID         string `json:"asset_id"`
	ExpectedBalance int64  `json:"expected_balance"`
	LedgerBalance   int64  `json:"ledger_balance"`
	Match           bool   `json:"match"`
}

// AccountSummaryResponse represents a compact view of an account
type AccountSummaryResponse struct {
	AccountID          string                `json:"account_id"`
	Balances           []BalanceResponse     `json:"balances"`
	RecentTransactions []TransactionResponse `json:"recent_transactions"`
}

// Webhook represents a webhook subscription
type Webhook struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Secret    string    `json:"-"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookResponse represents a webhook response
type WebhookResponse struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookCreateRequest represents a webhook creation request
type WebhookCreateRequest struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// WebhookUpdateRequest represents a webhook update request
type WebhookUpdateRequest struct {
	IsActive *bool `json:"is_active"`
}

// WebhookDispatchResult represents a webhook dispatch result
type WebhookDispatchResult struct {
	Attempted int `json:"attempted"`
	Sent      int `json:"sent"`
	Failed    int `json:"failed"`
}

// WebhookDispatchEvent represents a pending event ready for dispatch
type WebhookDispatchEvent struct {
	EventID      string
	WebhookID    string
	URL          string
	Secret       string
	EventType    string
	Payload      string
	AttemptCount int
}

// StatementDay represents a daily statement row
type StatementDay struct {
	Date   time.Time `json:"date"`
	Credit int64     `json:"credit"`
	Debit  int64     `json:"debit"`
	Net    int64     `json:"net"`
}

// StatementResponse represents a statement response
type StatementResponse struct {
	AccountID string         `json:"account_id"`
	AssetID   string         `json:"asset_id"`
	From      time.Time      `json:"from"`
	To        time.Time      `json:"to"`
	Days      []StatementDay `json:"days"`
}
