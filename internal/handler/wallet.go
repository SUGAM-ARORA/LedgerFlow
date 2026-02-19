package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/dino-ventures/ledgerflow/internal/service"
	"github.com/gorilla/mux"
)

// Handler holds service dependencies and handles HTTP requests
type Handler struct {
	walletService *service.WalletService
}

// NewHandler creates a new HTTP handler
func NewHandler(walletService *service.WalletService) *Handler {
	return &Handler{
		walletService: walletService,
	}
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// respondWithError sends a JSON error response
func respondWithError(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Code:    code,
		Message: message,
	})
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// ProcessTransaction handles transaction requests
// POST /api/v1/transactions
func (h *Handler) ProcessTransaction(w http.ResponseWriter, r *http.Request) {
	var req domain.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	defer r.Body.Close()

	// Validate request fields
	if req.AssetID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "asset_id is required")
		return
	}
	if req.AccountID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "account_id is required")
		return
	}
	if req.Amount <= 0 {
		respondWithError(w, http.StatusBadRequest, domain.ErrInvalidAmount, "amount must be greater than zero")
		return
	}
	if req.Type == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "type is required")
		return
	}

	// Process transaction with idempotency
	tx, err := h.walletService.ProcessTransaction(r.Context(), req)
	if err != nil {
		status := http.StatusInternalServerError
		if customErr, ok := err.(*domain.CustomError); ok {
			switch customErr.Code {
			case domain.ErrAccountNotFound, domain.ErrAssetNotFound:
				status = http.StatusNotFound
			case domain.ErrInsufficientBalance:
				status = http.StatusBadRequest
			case domain.ErrInvalidAmount, domain.ErrInvalidTransaction:
				status = http.StatusBadRequest
			}
			respondWithError(w, status, customErr.Code, customErr.Message)
		} else {
			respondWithError(w, status, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, tx)
}

// GetBalance retrieves the balance of an account
// GET /api/v1/accounts/{account_id}/assets/{asset_id}/balance
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]
	assetID := vars["asset_id"]

	if accountID == "" || assetID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id and asset_id are required")
		return
	}

	balance, err := h.walletService.GetBalance(r.Context(), accountID, assetID)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound || customErr.Code == domain.ErrAssetNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve balance")
		return
	}

	respondWithJSON(w, http.StatusOK, balance)
}

// GetAllBalances retrieves all balances for an account
// GET /api/v1/accounts/{account_id}/balances
func (h *Handler) GetAllBalances(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	if accountID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id is required")
		return
	}

	balances, err := h.walletService.GetAllBalances(r.Context(), accountID)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve balances")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"balances": balances,
	})
}

// GetTransactionHistory retrieves transaction history
// GET /api/v1/accounts/{account_id}/transactions?limit=20&offset=0
func (h *Handler) GetTransactionHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	if accountID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id is required")
		return
	}

	// Parse pagination
	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	txs, err := h.walletService.GetTransactionHistory(r.Context(), accountID, limit, offset)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve transactions")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"transactions": txs,
	})
}

// GetTransactionByID retrieves a single transaction
// GET /api/v1/transactions/{transaction_id}
func (h *Handler) GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	transactionID := vars["transaction_id"]

	if transactionID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "transaction_id is required")
		return
	}

	tx, err := h.walletService.GetTransactionByID(r.Context(), transactionID)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrTransactionFailed {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve transaction")
		return
	}

	respondWithJSON(w, http.StatusOK, tx)
}

// GetAccountLedger retrieves ledger entries for an account
// GET /api/v1/accounts/{account_id}/ledger?limit=20&offset=0
func (h *Handler) GetAccountLedger(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	if accountID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id is required")
		return
	}

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	entries, err := h.walletService.GetAccountLedger(r.Context(), accountID, limit, offset)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve ledger")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
	})
}

// VerifyLedgerBalance checks ledger-derived balance vs stored balance
// GET /api/v1/accounts/{account_id}/assets/{asset_id}/ledger/verify
func (h *Handler) VerifyLedgerBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]
	assetID := vars["asset_id"]

	if accountID == "" || assetID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id and asset_id are required")
		return
	}

	result, err := h.walletService.VerifyLedgerBalance(r.Context(), accountID, assetID)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound || customErr.Code == domain.ErrAssetNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to verify ledger")
		return
	}

	respondWithJSON(w, http.StatusOK, result)
}

// GetAccountSummary returns balances and recent transactions
// GET /api/v1/accounts/{account_id}/summary?recent_limit=10
func (h *Handler) GetAccountSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	if accountID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id is required")
		return
	}

	recentLimit := 10
	if l := r.URL.Query().Get("recent_limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			recentLimit = parsed
		}
	}

	summary, err := h.walletService.GetAccountSummary(r.Context(), accountID, recentLimit)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve account summary")
		return
	}

	respondWithJSON(w, http.StatusOK, summary)
}

// ListAssets retrieves all asset definitions
// GET /api/v1/assets
func (h *Handler) ListAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := h.walletService.ListAssets(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list assets")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"assets": assets,
	})
}

// ListAccounts retrieves all accounts, optionally filtered by account_type
// GET /api/v1/accounts?account_type=user|system
func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	accountType := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("account_type")))
	if accountType != "" && accountType != "user" && accountType != "system" {
		respondWithError(w, http.StatusBadRequest, "INVALID_PARAM", "account_type must be user or system")
		return
	}

	accounts, err := h.walletService.ListAccounts(r.Context(), accountType)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list accounts")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"accounts": accounts,
	})
}

// GetStatement retrieves a daily statement for an account and asset
// GET /api/v1/accounts/{account_id}/assets/{asset_id}/statement?from=YYYY-MM-DD&to=YYYY-MM-DD
func (h *Handler) GetStatement(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]
	assetID := vars["asset_id"]

	if accountID == "" || assetID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "account_id and asset_id are required")
		return
	}

	from, to, err := parseDateRange(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_PARAM", err.Error())
		return
	}

	statement, err := h.walletService.GetStatement(r.Context(), accountID, assetID, from, to)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			if customErr.Code == domain.ErrAccountNotFound || customErr.Code == domain.ErrAssetNotFound {
				respondWithError(w, http.StatusNotFound, customErr.Code, customErr.Message)
				return
			}
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve statement")
		return
	}

	respondWithJSON(w, http.StatusOK, statement)
}

// CreateWebhook registers a webhook
// POST /api/v1/webhooks
func (h *Handler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	var req domain.WebhookCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	defer r.Body.Close()

	webhook, err := h.walletService.CreateWebhook(r.Context(), req)
	if err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			respondWithError(w, http.StatusBadRequest, customErr.Code, customErr.Message)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create webhook")
		return
	}

	respondWithJSON(w, http.StatusCreated, webhook)
}

// ListWebhooks retrieves all webhooks
// GET /api/v1/webhooks
func (h *Handler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	webhooks, err := h.walletService.ListWebhooks(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list webhooks")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"webhooks": webhooks,
	})
}

// UpdateWebhook updates a webhook's active status
// PATCH /api/v1/webhooks/{webhook_id}
func (h *Handler) UpdateWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	webhookID := vars["webhook_id"]

	if webhookID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "webhook_id is required")
		return
	}

	var req domain.WebhookUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	defer r.Body.Close()

	if err := h.walletService.UpdateWebhook(r.Context(), webhookID, req); err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			status := http.StatusBadRequest
			if customErr.Code == domain.ErrWebhookNotFound {
				status = http.StatusNotFound
			}
			respondWithError(w, status, customErr.Code, customErr.Message)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update webhook")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"status": "updated",
	})
}

// DeleteWebhook removes a webhook
// DELETE /api/v1/webhooks/{webhook_id}
func (h *Handler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	webhookID := vars["webhook_id"]

	if webhookID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_PARAM", "webhook_id is required")
		return
	}

	if err := h.walletService.DeleteWebhook(r.Context(), webhookID); err != nil {
		if customErr, ok := err.(*domain.CustomError); ok {
			status := http.StatusBadRequest
			if customErr.Code == domain.ErrWebhookNotFound {
				status = http.StatusNotFound
			}
			respondWithError(w, status, customErr.Code, customErr.Message)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete webhook")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"status": "deleted",
	})
}

// DispatchWebhooks triggers delivery of pending webhook events
// POST /api/v1/webhooks/dispatch?limit=50
func (h *Handler) DispatchWebhooks(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	result, err := h.walletService.DispatchWebhookEvents(r.Context(), limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to dispatch webhooks")
		return
	}

	respondWithJSON(w, http.StatusOK, result)
}

// HealthCheck provides a health check endpoint
// GET /api/v1/health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// RegisterRoutes registers all HTTP routes
func RegisterRoutes(router *mux.Router, handler *Handler) {
	v1 := router.PathPrefix("/api/v1").Subrouter()

	// Health check
	v1.HandleFunc("/health", handler.HealthCheck).Methods("GET")

	// Transaction endpoints
	v1.HandleFunc("/transactions", handler.ProcessTransaction).Methods("POST")
	v1.HandleFunc("/transactions/{transaction_id}", handler.GetTransactionByID).Methods("GET")

	// Balance endpoints
	v1.HandleFunc("/accounts/{account_id}/assets/{asset_id}/balance", handler.GetBalance).Methods("GET")
	v1.HandleFunc("/accounts/{account_id}/balances", handler.GetAllBalances).Methods("GET")
	v1.HandleFunc("/accounts/{account_id}/assets/{asset_id}/ledger/verify", handler.VerifyLedgerBalance).Methods("GET")
	v1.HandleFunc("/accounts/{account_id}/assets/{asset_id}/statement", handler.GetStatement).Methods("GET")

	// Transaction history
	v1.HandleFunc("/accounts/{account_id}/transactions", handler.GetTransactionHistory).Methods("GET")

	// Ledger endpoints
	v1.HandleFunc("/accounts/{account_id}/ledger", handler.GetAccountLedger).Methods("GET")

	// Summary endpoints
	v1.HandleFunc("/accounts/{account_id}/summary", handler.GetAccountSummary).Methods("GET")

	// Catalog endpoints
	v1.HandleFunc("/assets", handler.ListAssets).Methods("GET")
	v1.HandleFunc("/accounts", handler.ListAccounts).Methods("GET")

	// Webhook endpoints
	v1.HandleFunc("/webhooks", handler.CreateWebhook).Methods("POST")
	v1.HandleFunc("/webhooks", handler.ListWebhooks).Methods("GET")
	v1.HandleFunc("/webhooks/{webhook_id}", handler.UpdateWebhook).Methods("PATCH")
	v1.HandleFunc("/webhooks/{webhook_id}", handler.DeleteWebhook).Methods("DELETE")
	v1.HandleFunc("/webhooks/dispatch", handler.DispatchWebhooks).Methods("POST")
}

func parseDateRange(r *http.Request) (time.Time, time.Time, error) {
	layout := "2006-01-02"
	fromParam := strings.TrimSpace(r.URL.Query().Get("from"))
	toParam := strings.TrimSpace(r.URL.Query().Get("to"))

	now := time.Now().UTC()
	from := now.AddDate(0, 0, -30)
	to := now

	if fromParam != "" {
		parsed, err := time.Parse(layout, fromParam)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("from must be YYYY-MM-DD")
		}
		from = parsed
	}
	if toParam != "" {
		parsed, err := time.Parse(layout, toParam)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("to must be YYYY-MM-DD")
		}
		to = parsed
	}

	// Include the end day by moving to next day midnight
	endExclusive := to.AddDate(0, 0, 1)
	return from, endExclusive, nil
}
