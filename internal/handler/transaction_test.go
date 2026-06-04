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

type mockTransactionService struct {
	submitErr error
}

func (m *mockTransactionService) Submit(_ context.Context, req model.CreateTransactionRequest) error {
	return m.submitErr
}

func TestSubmitTransactionValidation(t *testing.T) {
	h := NewTransactionHandler(&mockTransactionService{})

	tests := []struct {
		name            string
		body            string
		headers         map[string]string
		wantStatus      int
		wantErrorSubStr string
	}{
		{
			name:            "missing content type",
			body:            `{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`,
			headers:         map[string]string{"Idempotency-Key": "key1"},
			wantStatus:      http.StatusUnsupportedMediaType,
			wantErrorSubStr: "Content-Type",
		},
		{
			name:            "invalid json body",
			body:            `{invalid}`,
			headers:         map[string]string{"Content-Type": "application/json", "Idempotency-Key": "key1"},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "invalid JSON request body",
		},
		{
			name:            "missing source_account_id",
			body:            `{"source_account_id": 0, "destination_account_id": 2, "amount": "100.00"}`,
			headers:         map[string]string{"Content-Type": "application/json", "Idempotency-Key": "key1"},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "source_account_id is required and must be a positive integer",
		},
		{
			name:            "missing destination_account_id",
			body:            `{"source_account_id": 1, "destination_account_id": 0, "amount": "100.00"}`,
			headers:         map[string]string{"Content-Type": "application/json", "Idempotency-Key": "key1"},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "destination_account_id is required and must be a positive integer",
		},
		{
			name:            "missing amount",
			body:            `{"source_account_id": 1, "destination_account_id": 2, "amount": ""}`,
			headers:         map[string]string{"Content-Type": "application/json", "Idempotency-Key": "key1"},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "amount is required",
		},
		{
			name:            "missing idempotency key",
			body:            `{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`,
			headers:         map[string]string{"Content-Type": "application/json"},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "Idempotency-Key header is required",
		},
		{
			name:            "idempotency key too long",
			body:            `{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`,
			headers:         map[string]string{"Content-Type": "application/json", "Idempotency-Key": strings.Repeat("a", 65)},
			wantStatus:      http.StatusBadRequest,
			wantErrorSubStr: "Idempotency-Key header must not exceed 64 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(tt.body))
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()

			h.SubmitTransaction(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			var resp errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if tt.wantErrorSubStr != "" && !strings.Contains(resp.Error, tt.wantErrorSubStr) {
				t.Fatalf("expected error %q, got %q", tt.wantErrorSubStr, resp.Error)
			}
		})
	}
}

func TestContentTypeVariations(t *testing.T) {
	service := &mockTransactionService{}
	h := NewTransactionHandler(service)

	tests := []struct {
		name        string
		contentType string
	}{
		{"application/json", "application/json"},
		{"application/json with charset", "application/json; charset=utf-8"},
		{"application/json without spaces", "application/json;charset=utf-8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`))
			req.Header.Set("Content-Type", tt.contentType)
			req.Header.Set("Idempotency-Key", "key1")
			rec := httptest.NewRecorder()

			h.SubmitTransaction(rec, req)

			if rec.Code != http.StatusCreated {
				t.Fatalf("content type %q expected status %d, got %d: %s", tt.contentType, http.StatusCreated, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestSubmitTransaction_HappyPath(t *testing.T) {
	service := &mockTransactionService{submitErr: nil}
	h := NewTransactionHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()

	h.SubmitTransaction(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
	}
}

func TestSubmitTransaction_InsufficientFunds(t *testing.T) {
	service := &mockTransactionService{submitErr: &service.InsufficientFundsError{Message: "insufficient funds"}}
	h := NewTransactionHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()

	h.SubmitTransaction(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != "insufficient funds" {
		t.Fatalf("expected error %q, got %q", "insufficient funds", resp.Error)
	}
}

func TestSubmitTransaction_AccountNotFound(t *testing.T) {
	service := &mockTransactionService{submitErr: &service.NotFoundError{Message: "account not found"}}
	h := NewTransactionHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id": 1, "destination_account_id": 2, "amount": "100.00"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key1")
	rec := httptest.NewRecorder()

	h.SubmitTransaction(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rec.Code, rec.Body.String())
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != "account not found" {
		t.Fatalf("expected error %q, got %q", "account not found", resp.Error)
	}
}
