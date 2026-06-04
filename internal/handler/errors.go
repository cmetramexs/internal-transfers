package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/cmetramexs/internal-transfers/internal/service"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse{Error: message}) //nolint:errcheck
}

func mapServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch e := err.(type) {
	case *service.ValidationError:
		writeError(w, http.StatusBadRequest, e.Message)
	case *service.NotFoundError:
		writeError(w, http.StatusNotFound, e.Message)
	case *service.ConflictError:
		writeError(w, http.StatusConflict, e.Message)
	case *service.InsufficientFundsError:
		writeError(w, http.StatusUnprocessableEntity, e.Message)
	default:
		slog.Error("internal server error", "method", r.Method, "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// validateContentType returns true if valid, false if error response was written.
func validateContentType(w http.ResponseWriter, r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	if ct == "" || (ct != "application/json" && !isJSONContentType(ct)) {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	return true
}

// isJSONContentType handles "application/json; charset=utf-8" variants.
func isJSONContentType(ct string) bool {
	if len(ct) < 16 {
		return false
	}
	if ct[:16] != "application/json" {
		return false
	}
	if len(ct) > 16 {
		return ct[16] == ';' || ct[16] == ' '
	}
	return true
}
