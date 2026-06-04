package service

import (
	"context"
	"errors"
	"testing"

	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// mockTx implements pgx.Tx with no-op methods sufficient for tests.
type mockTx struct {
	committed bool
	rolled    bool
}

func (f *mockTx) Begin(ctx context.Context) (pgx.Tx, error) { return nil, nil }
func (f *mockTx) Commit(ctx context.Context) error          { f.committed = true; return nil }
func (f *mockTx) Rollback(ctx context.Context) error        { f.rolled = true; return nil }
func (f *mockTx) CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (f *mockTx) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults { return nil }
func (f *mockTx) LargeObjects() pgx.LargeObjects                               { return pgx.LargeObjects{} }
func (f *mockTx) Prepare(ctx context.Context, name, sql string) (*pgconn.StatementDescription, error) {
	return nil, nil
}
func (f *mockTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (f *mockTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil
}
func (f *mockTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row { return nil }
func (f *mockTx) Conn() *pgx.Conn                                               { return nil }

// mockTxBeginner returns the mockTx.
type mockTxBeginner struct {
	tx  *mockTx
	err error
}

func (m *mockTxBeginner) BeginTx(ctx context.Context) (pgx.Tx, error) {
	if m.tx == nil && m.err == nil {
		m.tx = &mockTx{}
	}
	return m.tx, m.err
}

// mockAccountRepo for get/update behaviour.
type mockAccountRepoTx struct {
	accounts    map[int64]*model.Account
	getErr      error
	updateCalls []struct {
		AccountID  int64
		NewBalance string
	}
}

func (m *mockAccountRepoTx) Create(ctx context.Context, accountID int64, initialBalance string) error {
	return nil
}
func (m *mockAccountRepoTx) GetByID(ctx context.Context, accountID int64) (*model.Account, error) {
	if a, ok := m.accounts[accountID]; ok {
		return a, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (m *mockAccountRepoTx) GetByIDForUpdate(ctx context.Context, tx pgx.Tx, accountID int64) (*model.Account, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if a, ok := m.accounts[accountID]; ok {
		return a, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (m *mockAccountRepoTx) UpdateBalance(ctx context.Context, tx pgx.Tx, accountID int64, newBalance string) error {
	m.updateCalls = append(m.updateCalls, struct {
		AccountID  int64
		NewBalance string
	}{AccountID: accountID, NewBalance: newBalance})
	if a, ok := m.accounts[accountID]; ok {
		a.Balance = newBalance
		return nil
	}
	return repository.ErrAccountNotFound
}
func (m *mockAccountRepoTx) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

// mockTransactionRepo
type mockTransactionRepo struct {
	created []struct {
		Source, Dest int64
		Amount       string
	}
	err error
}

func (m *mockTransactionRepo) Create(ctx context.Context, tx pgx.Tx, sourceID, destID int64, amount string) error {
	m.created = append(m.created, struct {
		Source, Dest int64
		Amount       string
	}{Source: sourceID, Dest: destID, Amount: amount})
	return m.err
}

type mockIdempotencyRepo struct {
	exists      bool
	err         error
	createdKeys []string
}

func (m *mockIdempotencyRepo) Exists(ctx context.Context, tx pgx.Tx, key string) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.exists, nil
}

func (m *mockIdempotencyRepo) Create(ctx context.Context, tx pgx.Tx, key string) error {
	if m.err != nil {
		return m.err
	}
	m.createdKeys = append(m.createdKeys, key)
	return nil
}

func TestSubmitTransaction_HappyPath(t *testing.T) {
	txBegin := &mockTxBeginner{tx: &mockTx{}}
	accRepo := &mockAccountRepoTx{accounts: map[int64]*model.Account{1: {AccountID: 1, Balance: "1000"}, 2: {AccountID: 2, Balance: "50"}}}
	trRepo := &mockTransactionRepo{}
	idempotencyRepo := &mockIdempotencyRepo{}
	svc := NewTransactionService(txBegin, accRepo, trRepo, idempotencyRepo)

	req := model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 2, Amount: "250.5", IdempotencyKey: "abc123"}
	if err := svc.Submit(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// verify balances updated
	if len(accRepo.updateCalls) != 2 {
		t.Fatalf("expected 2 update calls, got %d", len(accRepo.updateCalls))
	}
	// find source update
	var src, dst string
	for _, c := range accRepo.updateCalls {
		if c.AccountID == 1 {
			src = c.NewBalance
		}
		if c.AccountID == 2 {
			dst = c.NewBalance
		}
	}
	if src != "749.5" {
		t.Fatalf("unexpected source balance %q", src)
	}
	if dst != "300.5" {
		t.Fatalf("unexpected dest balance %q", dst)
	}
	// transaction recorded
	if len(trRepo.created) != 1 {
		t.Fatalf("expected 1 created transaction, got %d", len(trRepo.created))
	}
	if trRepo.created[0].Amount != "250.5" {
		t.Fatalf("unexpected recorded amount %q", trRepo.created[0].Amount)
	}
	// tx committed
	if !txBegin.tx.committed {
		t.Fatalf("expected tx to be committed")
	}
}

func TestSubmitTransactionValidation(t *testing.T) {
	txBegin := &mockTxBeginner{}
	accRepo := &mockAccountRepoTx{accounts: map[int64]*model.Account{1: {AccountID: 1, Balance: "100"}, 2: {AccountID: 2, Balance: "50"}}}
	trRepo := &mockTransactionRepo{}
	idempotencyRepo := &mockIdempotencyRepo{}
	svc := NewTransactionService(txBegin, accRepo, trRepo, idempotencyRepo)

	cases := []struct {
		name string
		req  model.CreateTransactionRequest
	}{
		{"invalid source id", model.CreateTransactionRequest{SourceAccountID: 0, DestinationAccountID: 2, Amount: "1", IdempotencyKey: "key1"}},
		{"invalid dest id", model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 0, Amount: "1", IdempotencyKey: "key2"}},
		{"same accounts", model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 1, Amount: "1", IdempotencyKey: "key3"}},
		{"invalid amount", model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 2, Amount: "", IdempotencyKey: "key4"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := svc.Submit(context.Background(), c.req); err == nil {
				t.Fatalf("expected error for %s, got nil", c.name)
			} else {
				if _, ok := err.(*ValidationError); !ok {
					t.Fatalf("expected ValidationError, got %T", err)
				}
			}
		})
	}
}

func TestSubmitTransaction_Idempotency(t *testing.T) {
	txBegin := &mockTxBeginner{tx: &mockTx{}}
	accRepo := &mockAccountRepoTx{accounts: map[int64]*model.Account{1: {AccountID: 1, Balance: "100"}, 2: {AccountID: 2, Balance: "50"}}}
	trRepo := &mockTransactionRepo{}
	idempotencyRepo := &mockIdempotencyRepo{exists: true}
	svc := NewTransactionService(txBegin, accRepo, trRepo, idempotencyRepo)

	req := model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 2, Amount: "10", IdempotencyKey: "abc123"}
	if err := svc.Submit(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// verify no updates or transaction created
	if len(accRepo.updateCalls) != 0 {
		t.Fatalf("expected 0 update calls, got %d", len(accRepo.updateCalls))
	}
	if len(trRepo.created) != 0 {
		t.Fatalf("expected 0 created transactions, got %d", len(trRepo.created))
	}
	// tx rolled back
	if !txBegin.tx.rolled {
		t.Fatalf("expected tx to be rolled back")
	}

}

func TestSubmitTransaction_AccountNotFound(t *testing.T) {
	txBegin := &mockTxBeginner{tx: &mockTx{}}
	accRepo := &mockAccountRepoTx{accounts: map[int64]*model.Account{1: {AccountID: 1, Balance: "100"}}}
	trRepo := &mockTransactionRepo{}
	idempotencyRepo := &mockIdempotencyRepo{}
	svc := NewTransactionService(txBegin, accRepo, trRepo, idempotencyRepo)

	// Destination missing
	req := model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 2, Amount: "10"}
	if err := svc.Submit(context.Background(), req); err == nil {
		t.Fatal("expected NotFoundError, got nil")
	} else {
		if _, ok := err.(*NotFoundError); !ok {
			t.Fatalf("expected NotFoundError, got %T", err)
		}
	}
}

func TestSubmitTransaction_InsufficientFunds(t *testing.T) {
	txBegin := &mockTxBeginner{tx: &mockTx{}}
	accRepo := &mockAccountRepoTx{accounts: map[int64]*model.Account{1: {AccountID: 1, Balance: "5"}, 2: {AccountID: 2, Balance: "0"}}}
	trRepo := &mockTransactionRepo{}
	idempotencyRepo := &mockIdempotencyRepo{}
	svc := NewTransactionService(txBegin, accRepo, trRepo, idempotencyRepo)

	req := model.CreateTransactionRequest{SourceAccountID: 1, DestinationAccountID: 2, Amount: "10", IdempotencyKey: "key1"}
	if err := svc.Submit(context.Background(), req); err == nil {
		t.Fatal("expected InsufficientFundsError, got nil")
	} else {
		if _, ok := err.(*InsufficientFundsError); !ok {
			t.Fatalf("expected InsufficientFundsError, got %T", err)
		}
	}
}
