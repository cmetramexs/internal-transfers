package service

import (
	"context"
	"errors"
	"testing"

	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/repository"
	"github.com/jackc/pgx/v5"
)

// mockRepo implements repository.AccountRepo minimally for tests.
type mockRepo struct {
	createErr error
	getAcct   *model.Account
	getErr    error
}

func (m *mockRepo) Create(ctx context.Context, accountID int64, initialBalance string) error {
	return m.createErr
}
func (m *mockRepo) GetByID(ctx context.Context, accountID int64) (*model.Account, error) {
	return m.getAcct, m.getErr
}
func (m *mockRepo) GetByIDForUpdate(ctx context.Context, tx pgx.Tx, accountID int64) (*model.Account, error) {
	return nil, errors.New("not implemented")
}
func (m *mockRepo) UpdateBalance(ctx context.Context, tx pgx.Tx, accountID int64, newBalance string) error {
	return errors.New("not implemented")
}
func (m *mockRepo) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

func TestAccountService_Create(t *testing.T) {
	ctx := context.Background()

	// Validation: account_id
	svc := NewAccountService(&mockRepo{})
	if err := svc.Create(ctx, model.CreateAccountRequest{AccountID: 0, InitialBalance: "0"}); err == nil {
		t.Fatal("expected validation error for account_id=0, got nil")
	} else {
		if _, ok := err.(*ValidationError); !ok {
			t.Fatalf("expected ValidationError, got %T", err)
		}
	}

	// Validation: initial_balance
	if err := svc.Create(ctx, model.CreateAccountRequest{AccountID: 1, InitialBalance: ""}); err == nil {
		t.Fatal("expected validation error for empty initial_balance, got nil")
	} else {
		if _, ok := err.(*ValidationError); !ok {
			t.Fatalf("expected ValidationError, got %T", err)
		}
	}

	// Conflict from repo
	confRepo := &mockRepo{createErr: repository.ErrAccountAlreadyExists}
	svc = NewAccountService(confRepo)
	if err := svc.Create(ctx, model.CreateAccountRequest{AccountID: 1, InitialBalance: "100"}); err == nil {
		t.Fatal("expected conflict error, got nil")
	} else {
		if _, ok := err.(*ConflictError); !ok {
			t.Fatalf("expected ConflictError, got %T", err)
		}
	}

	// Happy path
	happyRepo := &mockRepo{createErr: nil}
	svc = NewAccountService(happyRepo)
	if err := svc.Create(ctx, model.CreateAccountRequest{AccountID: 2, InitialBalance: "50.00"}); err != nil {
		t.Fatalf("expected nil error on create, got %v", err)
	}
}

func TestAccountService_GetByID(t *testing.T) {
	ctx := context.Background()

	svc := NewAccountService(&mockRepo{})
	if _, err := svc.GetByID(ctx, 0); err == nil {
		t.Fatal("expected validation error for account_id=0, got nil")
	} else {
		if _, ok := err.(*ValidationError); !ok {
			t.Fatalf("expected ValidationError, got %T", err)
		}
	}

	// Not found
	nfRepo := &mockRepo{getAcct: nil, getErr: repository.ErrAccountNotFound}
	svc = NewAccountService(nfRepo)
	if _, err := svc.GetByID(ctx, 10); err == nil {
		t.Fatal("expected NotFoundError, got nil")
	} else {
		if _, ok := err.(*NotFoundError); !ok {
			t.Fatalf("expected NotFoundError, got %T", err)
		}
	}

	// Happy path
	acct := &model.Account{AccountID: 5, Balance: "123.45"}
	hRepo := &mockRepo{getAcct: acct, getErr: nil}
	svc = NewAccountService(hRepo)
	resp, err := svc.GetByID(ctx, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.AccountID != acct.AccountID {
		t.Fatalf("expected account id %d, got %d", acct.AccountID, resp.AccountID)
	}
	if resp.Balance != acct.Balance {
		t.Fatalf("expected balance %q, got %q", acct.Balance, resp.Balance)
	}
}
