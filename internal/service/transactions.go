package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/repository"
)

type TransactionService struct {
	txBeginner      repository.TxBeginner
	accountRepo     repository.AccountRepo
	transactionRepo repository.TransactionRepo
	idempotencyRepo repository.IdempotencyRepo
}

func NewTransactionService(txBeginner repository.TxBeginner, accountRepo repository.AccountRepo, transactionRepo repository.TransactionRepo, idempotencyRepo repository.IdempotencyRepo) *TransactionService {
	return &TransactionService{
		txBeginner:      txBeginner,
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		idempotencyRepo: idempotencyRepo,
	}
}

// Submit processes a transfer. Locks accounts in ID order to prevent deadlocks.
func (s *TransactionService) Submit(ctx context.Context, req model.CreateTransactionRequest) error {
	if err := model.ValidateAccountID(req.SourceAccountID, "source_account_id"); err != nil {
		return &ValidationError{Message: err.Error()}
	}
	if err := model.ValidateAccountID(req.DestinationAccountID, "destination_account_id"); err != nil {
		return &ValidationError{Message: err.Error()}
	}
	if req.SourceAccountID == req.DestinationAccountID {
		return &ValidationError{Message: "source_account_id and destination_account_id must be different"}
	}
	if err := model.ValidatePositiveAmount(req.Amount, "amount"); err != nil {
		return &ValidationError{Message: err.Error()}
	}

	tx, err := s.txBeginner.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	exists, err := s.idempotencyRepo.Exists(ctx, tx, req.IdempotencyKey)
	if err != nil {
		return fmt.Errorf("failed to check idempotency key: %w", err)
	}
	if exists {
		return nil // silent success if key already exists
	}

	firstID, secondID := req.SourceAccountID, req.DestinationAccountID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	firstAccount, err := s.accountRepo.GetByIDForUpdate(ctx, tx, firstID)
	if err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return &NotFoundError{Message: fmt.Sprintf("account %d not found", firstID)}
		}
		return err
	}

	secondAccount, err := s.accountRepo.GetByIDForUpdate(ctx, tx, secondID)
	if err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return &NotFoundError{Message: fmt.Sprintf("account %d not found", secondID)}
		}
		return err
	}

	var sourceBalance, destBalance string
	if firstID == req.SourceAccountID {
		sourceBalance = firstAccount.Balance
		destBalance = secondAccount.Balance
	} else {
		sourceBalance = secondAccount.Balance
		destBalance = firstAccount.Balance
	}

	srcBal, err := decimal.NewFromString(sourceBalance)
	if err != nil {
		return fmt.Errorf("invalid source balance: %w", err)
	}
	dstBal, err := decimal.NewFromString(destBalance)
	if err != nil {
		return fmt.Errorf("invalid destination balance: %w", err)
	}
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}
	if srcBal.LessThan(amount) {
		return &InsufficientFundsError{Message: "insufficient funds in source account"}
	}

	newSourceBalance := srcBal.Sub(amount).String()
	newDestBalance := dstBal.Add(amount).String()
	if err := s.accountRepo.UpdateBalance(ctx, tx, req.SourceAccountID, newSourceBalance); err != nil {
		return err
	}

	if err := s.accountRepo.UpdateBalance(ctx, tx, req.DestinationAccountID, newDestBalance); err != nil {
		return err
	}

	if err := s.transactionRepo.Create(ctx, tx, req.SourceAccountID, req.DestinationAccountID, req.Amount); err != nil {
		return err
	}

	if err := s.idempotencyRepo.Create(ctx, tx, req.IdempotencyKey); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
