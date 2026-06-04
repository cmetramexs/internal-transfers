package handler

import (
	"encoding/json"
	"net/http"

	"github.com/cmetramexs/internal-transfers/internal/model"
)

type TransactionHandler struct {
	transactionService TransactionService
}

func NewTransactionHandler(transactionService TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

func (h *TransactionHandler) SubmitTransaction(w http.ResponseWriter, r *http.Request) {
	if !validateContentType(w, r) {
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeError(w, http.StatusBadRequest, "Idempotency-Key header is required")
		return
	}
	if len(idempotencyKey) > 64 {
		writeError(w, http.StatusBadRequest, "Idempotency-Key header must not exceed 64 characters")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req model.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	req.IdempotencyKey = idempotencyKey

	if req.SourceAccountID == 0 {
		writeError(w, http.StatusBadRequest, "source_account_id is required and must be a positive integer")
		return
	}
	if req.DestinationAccountID == 0 {
		writeError(w, http.StatusBadRequest, "destination_account_id is required and must be a positive integer")
		return
	}
	if req.Amount == "" {
		writeError(w, http.StatusBadRequest, "amount is required")
		return
	}

	if err := h.transactionService.Submit(r.Context(), req); err != nil {
		mapServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
