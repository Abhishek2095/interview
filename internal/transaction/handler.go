package transaction

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishek2095/interview/internal/platform/respond"
	"github.com/Abhishek2095/interview/pkg/logger"
)

type Handler struct {
	svc TransactionService
	log logger.Logger
}

func NewHandler(svc TransactionService, log logger.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

type createRequest struct {
	GroupID  string          `json:"group_id"`
	UserID   string          `json:"user_id"`
	Amount   int64           `json:"amount"`
	SplitWay SplitWay        `json:"split_way"`
	Splits   []splitInputReq `json:"splits"`
}

type splitInputReq struct {
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
	Percent int64  `json:"percent"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	splits := make([]SplitInput, len(req.Splits))
	for i, s := range req.Splits {
		splits[i] = SplitInput(s)
	}

	txn, err := h.svc.Create(r.Context(), &CreateTransactionInput{
		GroupID:  req.GroupID,
		UserID:   req.UserID,
		Amount:   req.Amount,
		SplitWay: req.SplitWay,
		Splits:   splits,
	})
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusCreated, txn)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	txns, err := h.svc.List(r.Context())
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, txns)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	txn, err := h.svc.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, txn)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var txn Transaction
	if err := json.NewDecoder(r.Body).Decode(&txn); err != nil {
		respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	updated, err := h.svc.Update(r.Context(), r.PathValue("id"), &txn)
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{"message": "transaction deleted"})
}
