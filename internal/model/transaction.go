package model

import "time"

type Transaction struct {
	ID                   string `json:"id"`
	SourceAccountID      int64  `json:"source_account_id"`
	DestinationAccountID int64  `json:"destination_account_id"`
	Amount               string `json:"amount"`
	CreatedAt            time.Time
}

type CreateTransactionRequest struct {
	SourceAccountID      int64  `json:"source_account_id"`
	DestinationAccountID int64  `json:"destination_account_id"`
	Amount               string `json:"amount"`
	IdempotencyKey       string `json:"-"` // from header, not JSON
}
