package handler

import (
	"context"

	"github.com/cmetramexs/internal-transfers/internal/model"
)

type AccountService interface {
	Create(ctx context.Context, req model.CreateAccountRequest) error
	GetByID(ctx context.Context, accountID int64) (*model.AccountResponse, error)
}

type TransactionService interface {
	Submit(ctx context.Context, req model.CreateTransactionRequest) error
}
