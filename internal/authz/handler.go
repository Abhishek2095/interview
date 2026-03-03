package authz

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Handler struct {
	Checker Checker
	Log     logger.Logger
}

func NewHandler(checker Checker, log logger.Logger) *Handler {
	return &Handler{Checker: checker, Log: log}
}

func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid request body: " + err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	resp, err := h.Checker.Check(r.Context(), &req)
	if err != nil {
		h.Log.Error("authz check failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type errResponse struct {
	Error string `json:"error"`
}
