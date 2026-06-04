package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cmetramexs/internal-transfers/internal/model"
)

type AccountHandler struct {
	accountService AccountService
}

func NewAccountHandler(accountService AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	if !validateContentType(w, r) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req model.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if req.AccountID == 0 {
		writeError(w, http.StatusBadRequest, "account_id is required and must be a positive integer")
		return
	}
	if req.InitialBalance == "" {
		writeError(w, http.StatusBadRequest, "initial_balance is required")
		return
	}

	if err := h.accountService.Create(r.Context(), req); err != nil {
		mapServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountIDStr := r.PathValue("account_id")
	if accountIDStr == "" {
		writeError(w, http.StatusBadRequest, "account_id path parameter is required")
		return
	}

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "account_id must be a valid integer")
		return
	}
	if accountID <= 0 {
		writeError(w, http.StatusBadRequest, "account_id must be a positive integer")
		return
	}

	resp, err := h.accountService.GetByID(r.Context(), accountID)
	if err != nil {
		mapServiceError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}
