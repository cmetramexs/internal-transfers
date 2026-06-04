package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cmetramexs/internal-transfers/internal/service"
)

func TestMapServiceError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
	}{
		{
			name:       "validation error",
			err:        &service.ValidationError{Message: "invalid input"},
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid input",
		},
		{
			name:       "not found error",
			err:        &service.NotFoundError{Message: "not found"},
			wantStatus: http.StatusNotFound,
			wantError:  "not found",
		},
		{
			name:       "conflict error",
			err:        &service.ConflictError{Message: "already exists"},
			wantStatus: http.StatusConflict,
			wantError:  "already exists",
		},
		{
			name:       "insufficient funds error",
			err:        &service.InsufficientFundsError{Message: "insufficient funds"},
			wantStatus: http.StatusUnprocessableEntity,
			wantError:  "insufficient funds",
		},
		{
			name:       "internal server error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantError:  "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/test", nil)
			mapServiceError(rec, req, tt.err)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			var resp errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if resp.Error != tt.wantError {
				t.Fatalf("expected error %q, got %q", tt.wantError, resp.Error)
			}
		})
	}
}

func TestIsJSONContentType(t *testing.T) {
	tests := []struct {
		contentType string
		want        bool
	}{
		{"application/json", true},
		{"application/json; charset=utf-8", true},
		{"application/json;charset=utf-8", true},
		{"application/json ; charset=utf-8", true},
		{"application/xml", false},
		{"application/jsonx", false},
		{"text/plain", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.contentType, func(t *testing.T) {
			got := isJSONContentType(tt.contentType)
			if got != tt.want {
				t.Fatalf("isJSONContentType(%q) = %v, want %v", tt.contentType, got, tt.want)
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, http.StatusTeapot, "I'm a teapot")

	if rec.Code != http.StatusTeapot {
		t.Fatalf("expected status %d, got %d", http.StatusTeapot, rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != "I'm a teapot" {
		t.Fatalf("expected error %q, got %q", "I'm a teapot", resp.Error)
	}
}
