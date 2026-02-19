package domain

import "fmt"

// CustomError represents domain-specific errors
type CustomError struct {
	Code    string
	Message string
	Err     error
}

func (e *CustomError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Error codes
const (
	ErrAccountNotFound     = "ACCOUNT_NOT_FOUND"
	ErrAssetNotFound       = "ASSET_NOT_FOUND"
	ErrInsufficientBalance = "INSUFFICIENT_BALANCE"
	ErrInvalidAmount       = "INVALID_AMOUNT"
	ErrTransactionFailed   = "TRANSACTION_FAILED"
	ErrDuplicateIdempKey   = "DUPLICATE_IDEMPOTENCY_KEY"
	ErrDatabaseError       = "DATABASE_ERROR"
	ErrInvalidTransaction  = "INVALID_TRANSACTION"
	ErrConcurrencyConflict = "CONCURRENCY_CONFLICT"
	ErrWebhookNotFound     = "WEBHOOK_NOT_FOUND"
)

// NewCustomError creates a new domain error
func NewCustomError(code, message string, err error) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
