package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cmetramexs/internal-transfers/internal/handler"
	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/repository"
	"github.com/cmetramexs/internal-transfers/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testServer sets up a full HTTP handler stack backed by a real database.
// Requires DATABASE_URL environment variable to be set.
func testServer(t *testing.T) (*http.ServeMux, *pgxpool.Pool) {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set, skipping integration test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	// Clean tables before each test
	_, err = pool.Exec(ctx, "DELETE FROM idempotency_keys")
	if err != nil {
		t.Fatalf("failed to clean idempotency_keys table: %v", err)
	}
	_, err = pool.Exec(ctx, "DELETE FROM transactions")
	if err != nil {
		t.Fatalf("failed to clean transactions table: %v", err)
	}
	_, err = pool.Exec(ctx, "DELETE FROM accounts")
	if err != nil {
		t.Fatalf("failed to clean accounts table: %v", err)
	}

	accountRepo := repository.NewAccountRepository(pool)
	transactionRepo := repository.NewTransactionRepository()
	idempotencyRepo := repository.NewIdempotencyRepository()

	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(accountRepo, accountRepo, transactionRepo, idempotencyRepo)

	accountHandler := handler.NewAccountHandler(accountService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", accountHandler.CreateAccount)
	mux.HandleFunc("GET /accounts/{account_id}", accountHandler.GetAccount)
	mux.HandleFunc("POST /transactions", transactionHandler.SubmitTransaction)

	t.Cleanup(func() {
		pool.Close()
	})

	return mux, pool
}

func TestIntegration_CreateAccount(t *testing.T) {
	mux, _ := testServer(t)

	// Create account successfully
	body := `{"account_id": 1, "initial_balance": "500.50"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// Duplicate account returns 409
	req = httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestIntegration_GetAccount(t *testing.T) {
	mux, _ := testServer(t)

	// Create account first
	body := `{"account_id": 10, "initial_balance": "250.123"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup: expected 201, got %d", rec.Code)
	}

	// Query account
	req = httptest.NewRequest(http.MethodGet, "/accounts/10", nil)
	req.SetPathValue("account_id", "10")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 20, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp model.AccountResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: 3%v", err)
	}
	if resp.AccountID != 10 {
		t.Errorf("account_id = %d, want 10", resp.AccountID)
	}
	if resp.Balance != "250.123" {
		t.Errorf("balance = %q, want %q", resp.Balance, "250.123")
	}

	// Query non-existent account returns 404
	req = httptest.NewRequest(http.MethodGet, "/accounts/9999", nil)
	req.SetPathValue("account_id", "9999")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestIntegration_SubmitTransaction(t *testing.T) {
	mux, _ := testServer(t)

	// Create source and destination accounts
	createAccount(t, mux, 100, "1000")
	createAccount(t, mux, 200, "500")

	// Submit transfer
	body := `{"source_account_id": 100, "destination_account_id": 200, "amount": "250.5"}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify source balance
	srcResp := getAccount(t, mux, "100")
	if srcResp.Balance != "749.5" {
		t.Errorf("source balance = %q, want %q", srcResp.Balance, "749.5")
	}

	// Verify destination balance
	dstResp := getAccount(t, mux, "200")
	if dstResp.Balance != "750.5" {
		t.Errorf("destination balance = %q, want %q", dstResp.Balance, "750.5")
	}
}

func TestIntegration_ValidationErrors(t *testing.T) {
	mux, _ := testServer(t)

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "negative account_id",
			body:       `{"account_id": -1, "initial_balance": "100"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "precision exceeds 5 decimals",
			body:       `{"account_id": 690, "initial_balance": "100.123456"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "amount exceeds max",
			body:       `{"account_id": 601, "initial_balance": "100000000000001"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid amount format",
			body:       `{"account_id": 602, "initial_balance": "abc"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative amount",
			body:       `{"account_id": 603, "initial_balance": "-50"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("expected %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestIntegration_InsufficientFunds(t *testing.T) {
	mux, _ := testServer(t)
	createAccount(t, mux, 300, "100")
	createAccount(t, mux, 400, "50")

	// Try to transfer more than source has
	body := `{"source_account_id": 300, "destination_account_id": 400, "amount": "100.00001"}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", rec.Code, rec.Body.String())
	}
	// Verify balances unchanged
	srcResp := getAccount(t, mux, "300")
	if srcResp.Balance != "100" {
		t.Errorf("source balance should be unchanged, got %q", srcResp.Balance)
	}
}

func TestIntegration_SelfTransfer(t *testing.T) {
	mux, _ := testServer(t)
	createAccount(t, mux, 500, "100")
	body := `{"source_account_id": 500, "destination_account_id": 500, "amount": "10"}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestIntegration_Idempotency(t *testing.T) {
	mux, _ := testServer(t)
	createAccount(t, mux, 600, "1000")
	createAccount(t, mux, 700, "500")

	body := `{"source_account_id": 600, "destination_account_id": 700, "amount": "250.5"}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify balances after first request
	srcResp := getAccount(t, mux, "600")
	dstResp := getAccount(t, mux, "700")
	src := srcResp.Balance
	dst := dstResp.Balance
	if src != "749.5" {
		t.Fatalf("unexpected source balance %q", src)
	}
	if dst != "750.5" {
		t.Fatalf("unexpected dest balance %q", dst)
	}

	// Send same request again with same idempotency key
	req = httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on idempotent retry, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify balances unchanged after retry
	srcResp = getAccount(t, mux, "600")
	dstResp = getAccount(t, mux, "700")
	src = srcResp.Balance
	dst = dstResp.Balance
	if src != "749.5" {
		t.Fatalf("unexpected source balance %q", src)
	}
	if dst != "750.5" {
		t.Fatalf("unexpected dest balance %q", dst)
	}
}

// Helper functions
func createAccount(t *testing.T, mux *http.ServeMux, id int64, balance string) {
	t.Helper()
	body := `{"account_id": ` + itoa(id) + `, "initial_balance": "` + balance + `"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to create account %d: %d %s", id, rec.Code, rec.Body.String())
	}
}

func getAccount(t *testing.T, mux *http.ServeMux, id string) model.AccountResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/accounts/"+id, nil)
	req.SetPathValue("account_id", id)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("failed to get account %s: %d %s", id, rec.Code, rec.Body.String())
	}
	var resp model.AccountResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode account response: %v", err)
	}
	return resp
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+(n%10))) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
