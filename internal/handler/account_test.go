package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/service"
)

type mockAccountService struct {
	createErr error
	getResp   *model.AccountResponse
	getErr    error
}

func (m *mockAccountService) Create(_ context.Context, req model.CreateAccountRequest) error {
	return m.createErr
}

func (m *mockAccountService) GetByID(_ context.Context, accountID int64) (*model.AccountResponse, error) {
	return m.getResp, m.getErr
}

func TestCreateAccountValidation(t *testing.T) {
	h := NewAccountHandler(&mockAccountService{})

	tests := []struct {
		name            string
		contentType     string
		body            string
		wantStatus      int
		wantErrorSubStr string
	}{
		{
			name:            "missing content type",
			contentType:     "",
			body:            `{"account_id": 1, "initial_balance": "100.00"}`,
			wantStatus:      http.StatusUnsupportedMediaType,
			wantErrorSubStr: "Content-Type",
		},
		{
			name:            "wrong content type",
			contentType:     "text/plain",
			body:            `{"account_id": 1, "initial_balance": "100.00"}`,
			wantStatus:      http.StatusUnsupportedMediaType,
			wantErrorSubStr: "Content-Type",
		},
		{
			name:            "invalid json request body",
			contentType:     "application/json",
			body:            `{invalid}`,
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "invalid JSON request body",
		},
		{
			name:            "missing account_id",
			contentType:     "application/json",
			body:            `{"account_id": 0, "initial_balance": "100.00"}`,
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "account_id is required and must be a positive integer",
		},
		{
			name:            "missing initial_balance",
			contentType:     "application/json",
			body:            `{"account_id": 1, "initial_balance": ""}`,
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "initial_balance is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()

			h.CreateAccount(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			var resp errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}
			if tt.wantErrorSubStr != "" && !strings.Contains(resp.Error, tt.wantErrorSubStr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErrorSubStr, resp.Error)
			}
		})
	}
}

func TestGetAccountValidation(t *testing.T) {
	h := NewAccountHandler(&mockAccountService{})

	tests := []struct {
		name            string
		pathValue       string
		wantStatus      int
		wantErrorSubStr string
	}{
		{
			name:            "missing path parameter",
			pathValue:       "",
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "required",
		},
		{
			name:            "invalid account_id format",
			pathValue:       "abc",
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "valid integer",
		},
		{
			name:            "negative account_id",
			pathValue:       "0",
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "positive integer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/accounts/", nil)
			req.SetPathValue("account_id", tt.pathValue)
			rec := httptest.NewRecorder()

			h.GetAccount(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			var resp errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}
			if tt.wantErrorSubStr != "" && !strings.Contains(resp.Error, tt.wantErrorSubStr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErrorSubStr, resp.Error)
			}
		})
	}
}

func TestCreateAccount_HappyPath(t *testing.T) {
	service := &mockAccountService{createErr: nil}
	h := NewAccountHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"account_id": 1, "initial_balance": "100.00"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateAccount(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %s", rec.Body.String())
	}
}

func TestCreateAccount_Conflict(t *testing.T) {
	service := &mockAccountService{createErr: &service.ConflictError{Message: "account already exists"}}
	h := NewAccountHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"account_id": 1, "initial_balance": "100.00"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateAccount(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d: %s", http.StatusConflict, rec.Code, rec.Body.String())
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if resp.Error != "account already exists" {
		t.Fatalf("expected error %q, got %q", "account already exists", resp.Error)
	}
}

func TestGetAccount_HappyPath(t *testing.T) {
	service := &mockAccountService{getResp: &model.AccountResponse{AccountID: 1, Balance: "500.00"}}
	h := NewAccountHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	req.SetPathValue("account_id", "1")
	rec := httptest.NewRecorder()

	h.GetAccount(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp model.AccountResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.AccountID != 1 {
		t.Fatalf("expected account ID 1, got %d", resp.AccountID)
	}
	if resp.Balance != "500.00" {
		t.Fatalf("expected balance 500.00, got %s", resp.Balance)
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	service := &mockAccountService{getErr: &service.NotFoundError{Message: "account not found"}}
	h := NewAccountHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	req.SetPathValue("account_id", "1")
	rec := httptest.NewRecorder()

	h.GetAccount(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}
