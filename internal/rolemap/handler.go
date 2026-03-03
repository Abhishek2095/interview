package rolemap

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Abhishek2095/interview/pkg/logger"
	"gorm.io/gorm"
)

type Handler struct {
	Svc RoleMapService
	Log logger.Logger
}

type errResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func NewHandler(svc RoleMapService, log logger.Logger) *Handler {
	return &Handler{Svc: svc, Log: log}
}

func (h *Handler) Assign(w http.ResponseWriter, r *http.Request) {
	var rm RoleMap
	if err := json.NewDecoder(r.Body).Decode(&rm); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	if err := h.Svc.Assign(r.Context(), &rm); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, rm)
}

func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID uint `json:"user_id"`
		RoleID uint `json:"role_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	if err := h.Svc.Revoke(r.Context(), body.UserID, body.RoleID); err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetByUser(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseUint(r.PathValue("user_id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid user_id"})
		return
	}
	maps, err := h.Svc.GetByUserID(r.Context(), uint(userID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, maps)
}

func (h *Handler) GetByRole(w http.ResponseWriter, r *http.Request) {
	roleID, err := strconv.ParseUint(r.PathValue("role_id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid role_id"})
		return
	}
	maps, err := h.Svc.GetByRoleID(r.Context(), uint(roleID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, maps)
}
