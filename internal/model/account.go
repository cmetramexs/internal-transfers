package model

import "time"

type Account struct {
	AccountID int64  `json:"account_id"`
	Balance   string `json:"balance"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateAccountRequest struct {
	AccountID      int64  `json:"account_id"`
	InitialBalance string `json:"initial_balance"`
}

type AccountResponse struct {
	AccountID int64  `json:"account_id"`
	Balance   string `json:"balance"`
}
