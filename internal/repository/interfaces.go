package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cmetramexs/internal-transfers/internal/model"
)

type TxBeginner interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
}

type AccountRepo interface {
	Create(ctx context.Context, accountID int64, initialBalance string) error
	GetByID(ctx context.Context, accountID int64) (*model.Account, error)
	GetByIDForUpdate(ctx context.Context, tx pgx.Tx, accountID int64) (*model.Account, error)
	UpdateBalance(ctx context.Context, tx pgx.Tx, accountID int64, newBalance string) error
}

type TransactionRepo interface {
	Create(ctx context.Context, tx pgx.Tx, sourceID, destID int64, amount string) error
}

type IdempotencyRepo interface {
	Exists(ctx context.Context, tx pgx.Tx, key string) (bool, error)
	Create(ctx context.Context, tx pgx.Tx, key string) error
}
