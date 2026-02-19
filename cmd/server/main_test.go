package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/dino-ventures/ledgerflow/config"
	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/dino-ventures/ledgerflow/internal/handler"
	"github.com/dino-ventures/ledgerflow/internal/infra"
	"github.com/dino-ventures/ledgerflow/internal/repository"
	"github.com/dino-ventures/ledgerflow/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func setupTestDB(t *testing.T) *sql.DB {
	cfg := config.Config{
		DB: config.DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "postgres",
			Name:     "ledgerflow_test",
			SSLMode:  "disable",
		},
	}

	db, err := infra.NewDatabase(infra.DBConfig{
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		DBName:   cfg.DB.Name,
		SSLMode:  cfg.DB.SSLMode,
	})
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := infra.RunMigrations(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return db
}

func setupTestAssets(t *testing.T, db *sql.DB) (string, string) {
	assetRepo := repository.NewAssetRepository(db)

	goldAsset, err := assetRepo.Create(context.Background(), "GOLD", "Gold Coins", "Test gold")
	if err != nil {
		t.Fatalf("Failed to create gold asset: %v", err)
	}

	diamondAsset, err := assetRepo.Create(context.Background(), "DIAMOND", "Diamonds", "Test diamonds")
	if err != nil {
		t.Fatalf("Failed to create diamond asset: %v", err)
	}

	return goldAsset.ID, diamondAsset.ID
}

func setupTestAccounts(t *testing.T, db *sql.DB) (string, string, string) {
	accountRepo := repository.NewAccountRepository(db)

	userID := uuid.New().String()
	userAccount, err := accountRepo.Create(context.Background(), &userID, "user", "Test User")
	if err != nil {
		t.Fatalf("Failed to create user account: %v", err)
	}

	systemAccount, err := accountRepo.Create(context.Background(), nil, "system", "Treasury")
	if err != nil {
		t.Fatalf("Failed to create system account: %v", err)
	}

	anotherUserID := uuid.New().String()
	anotherAccount, err := accountRepo.Create(context.Background(), &anotherUserID, "user", "Another User")
	if err != nil {
		t.Fatalf("Failed to create another account: %v", err)
	}

	return userAccount.ID, systemAccount.ID, anotherAccount.ID
}

func setupBalances(t *testing.T, db *sql.DB, accountID, assetID string, amount int64) {
	balanceRepo := repository.NewBalanceRepository(db)
	_, err := balanceRepo.CreateBalance(context.Background(), accountID, assetID, amount)
	if err != nil {
		t.Fatalf("Failed to create balance: %v", err)
	}
}

func TestProcessTopUpTransaction(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	goldAssetID, _ := setupTestAssets(t, db)
	userAccountID, _, _ := setupTestAccounts(t, db)
	setupBalances(t, db, userAccountID, goldAssetID, 1000)

	// Setup repositories and service
	assetRepo := repository.NewAssetRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	ledgerRepo := repository.NewLedgerEntryRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)

	walletService := service.NewWalletService(db, accountRepo, assetRepo, balanceRepo, transactionRepo, ledgerRepo, webhookRepo)
	walletHandler := handler.NewHandler(walletService)

	// Create request
	req := domain.TransactionRequest{
		IdempotencyKey: uuid.New().String(),
		AssetID:        goldAssetID,
		AccountID:      userAccountID,
		Type:           domain.TransactionTypeTopUp,
		Amount:         500,
		Description:    "Top-up test",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/transactions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	walletHandler.ProcessTransaction(w, httpReq)

	if w.Code != 201 {
		t.Errorf("Expected status 201, got %d", w.Code)
		t.Errorf("Response: %s", w.Body.String())
	}

	var response domain.TransactionResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.Amount != 500 {
		t.Errorf("Expected amount 500, got %d", response.Amount)
	}

	if response.Type != domain.TransactionTypeTopUp {
		t.Errorf("Expected type topup, got %s", response.Type)
	}
}

func TestInsufficientBalanceError(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	goldAssetID, _ := setupTestAssets(t, db)
	userAccountID, _, _ := setupTestAccounts(t, db)
	setupBalances(t, db, userAccountID, goldAssetID, 100) // Only 100 available

	assetRepo := repository.NewAssetRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	ledgerRepo := repository.NewLedgerEntryRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)

	walletService := service.NewWalletService(db, accountRepo, assetRepo, balanceRepo, transactionRepo, ledgerRepo, webhookRepo)
	walletHandler := handler.NewHandler(walletService)

	// Try to spend more than available
	req := domain.TransactionRequest{
		IdempotencyKey: uuid.New().String(),
		AssetID:        goldAssetID,
		AccountID:      userAccountID,
		Type:           domain.TransactionTypeSpend,
		Amount:         500, // More than 100 available
		Description:    "Spend test",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/transactions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	walletHandler.ProcessTransaction(w, httpReq)

	if w.Code != 400 {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestIdempotency(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	goldAssetID, _ := setupTestAssets(t, db)
	userAccountID, _, _ := setupTestAccounts(t, db)
	setupBalances(t, db, userAccountID, goldAssetID, 1000)

	assetRepo := repository.NewAssetRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	ledgerRepo := repository.NewLedgerEntryRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)

	walletService := service.NewWalletService(db, accountRepo, assetRepo, balanceRepo, transactionRepo, ledgerRepo, webhookRepo)

	idempotencyKey := uuid.New().String()
	req := domain.TransactionRequest{
		IdempotencyKey: idempotencyKey,
		AssetID:        goldAssetID,
		AccountID:      userAccountID,
		Type:           domain.TransactionTypeTopUp,
		Amount:         500,
		Description:    "Idempotency test",
	}

	// First request
	result1, err := walletService.ProcessTransaction(context.Background(), req)
	if err != nil {
		t.Fatalf("First transaction failed: %v", err)
	}

	// Second request with same idempotency key
	result2, err := walletService.ProcessTransaction(context.Background(), req)
	if err != nil {
		t.Fatalf("Second transaction failed: %v", err)
	}

	// Should return same transaction ID
	if result1.ID != result2.ID {
		t.Errorf("Expected same transaction ID, got %s and %s", result1.ID, result2.ID)
	}
}

func TestGetBalance(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	goldAssetID, _ := setupTestAssets(t, db)
	userAccountID, _, _ := setupTestAccounts(t, db)
	setupBalances(t, db, userAccountID, goldAssetID, 1500)

	assetRepo := repository.NewAssetRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	ledgerRepo := repository.NewLedgerEntryRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)

	walletService := service.NewWalletService(db, accountRepo, assetRepo, balanceRepo, transactionRepo, ledgerRepo, webhookRepo)
	walletHandler := handler.NewHandler(walletService)

	// Get balance via HTTP
	httpReq := httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/accounts/%s/assets/%s/balance", userAccountID, goldAssetID), nil)

	w := httptest.NewRecorder()
	router := mux.NewRouter()
	handler.RegisterRoutes(router, walletHandler)
	router.ServeHTTP(w, httpReq)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response domain.BalanceResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.Amount != 1500 {
		t.Errorf("Expected balance 1500, got %d", response.Amount)
	}
}
