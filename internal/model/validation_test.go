package model

import (
	"fmt"
	"testing"
)

func TestValidatePositiveAmount(t *testing.T) {
	tests := []struct {
		name      string
		amount    string
		wantError string
	}{
		{"valid positive amount", "1.00", ""},
		{"valid small amount", "0.00001", ""},
		{"invalid zero integer", "0", "amount must be greater than zero"},
		{"invalid zero decimal", "0.00000", "amount must be greater than zero"},
		{"invalid negative amount", "-1.00", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid empty amount", "", "amount is required"},
		{"invalid format", "abc", "amount must be a positive decimal with at most 5 decimal places"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePositiveAmount(tt.amount, "amount")
			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantError)
			}
			if err.Error() != tt.wantError {
				t.Fatalf("expected error %q, got %q", tt.wantError, err.Error())
			}
		})
	}
}

func TestValidateNonNegativeAmount(t *testing.T) {
	tests := []struct {
		name      string
		amount    string
		wantError string
	}{
		{"valid zero", "0", ""},
		{"valid integer", "1000", ""},
		{"valid integer with leading zeros", "0001", ""},
		{"valid one decimal", "1.0", ""},
		{"valid fraction", "0.12345", ""},
		{"invalid empty amount", "", "amount is required"},
		{"invalid leading whitespace", " 1.00", "amount must not have leading or trailing whitespace"},
		{"invalid trailing whitespace", "1.00 ", "amount must not have leading or trailing whitespace"},
		{"invalid whitespace inside", "1 0", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid format letters", "abc", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid multiple decimals", "1.2.3", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid missing fraction digits", "1.", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid missing integer digits", ".1", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid negative amount", "-1.00", "amount must be a positive decimal with at most 5 decimal places"},
		{"invalid too many decimals", "1.123456", "amount must be a positive decimal with at most 5 decimal places"},
		{"just below max", "999999999999.99999", ""},
		{"max allowed", "1000000000000", ""},
		{"max with decimals", "1000000000000.00000", ""},
		{"exceeds max integer", "1000000000001", "amount must not exceed 1000000000000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNonNegativeAmount(tt.amount, "amount")
			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantError)
			}
			if err.Error() != tt.wantError {
				t.Fatalf("expected error %q, got %q", tt.wantError, err.Error())
			}
		})
	}
}

func TestValidateAccountID(t *testing.T) {
	tests := []struct {
		name      string
		id        int64
		wantError string
	}{
		{"valid account ID", 1, ""},
		{"invalid zero ID", 0, "id must be a positive integer"},
		{"invalid zero ID", 0, "id must be a positive integer"},
		{"invalid negative ID", -5, "id must be a positive integer"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("id=%d", tt.id), func(t *testing.T) {
			err := ValidateAccountID(tt.id, "id")
			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantError)
			}
			if err.Error() != tt.wantError {
				t.Fatalf("expected error %q, got %q", tt.wantError, err.Error())
			}
		})
	}
}
