package service

import (
	"context"
	"errors"

	"github.com/cmetramexs/internal-transfers/internal/model"
	"github.com/cmetramexs/internal-transfers/internal/repository"
)

type AccountService struct {
	accountRepo repository.AccountRepo
}

func NewAccountService(accountRepo repository.AccountRepo) *AccountService {
	return &AccountService{accountRepo: accountRepo}
}

func (s *AccountService) Create(ctx context.Context, req model.CreateAccountRequest) error {
	if err := model.ValidateAccountID(req.AccountID, "account_id"); err != nil {
		return &ValidationError{Message: err.Error()}
	}
	if err := model.ValidateNonNegativeAmount(req.InitialBalance, "initial_balance"); err != nil {
		return &ValidationError{Message: err.Error()}
	}
	err := s.accountRepo.Create(ctx, req.AccountID, req.InitialBalance)
	if err != nil {
		if errors.Is(err, repository.ErrAccountAlreadyExists) {
			return &ConflictError{Message: "account already exists"}
		}
		return err
	}
	return nil
}

func (s *AccountService) GetByID(ctx context.Context, accountID int64) (*model.AccountResponse, error) {
	if err := model.ValidateAccountID(accountID, "account_id"); err != nil {
		return nil, &ValidationError{Message: err.Error()}
	}

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return nil, &NotFoundError{Message: "account not found"}
		}
		return nil, err
	}

	return &model.AccountResponse{
		AccountID: account.AccountID,
		Balance:   account.Balance,
	}, nil
}
