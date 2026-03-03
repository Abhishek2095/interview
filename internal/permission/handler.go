package permission

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/pkg/logger"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type errResponse struct {
	Error string `json:"error"`
}

type Handler struct {
	Svc PermissionService
	Log logger.Logger
}

func NewHandler(svc PermissionService, log logger.Logger) *Handler {
	return &Handler{Svc: svc, Log: log}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var p Permission
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	if err := h.Svc.Create(r.Context(), &p); err != nil {
		h.Log.Error("create permission", "error", err)
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	p, err := h.Svc.GetByID(r.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: "permission not found"})
			return
		}
		h.Log.Error("get permission", "error", err)
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	var p Permission
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	p.ID = uint(id)

	if err := h.Svc.Update(r.Context(), &p); err != nil {
		h.Log.Error("update permission", "error", err)
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	if err := h.Svc.Delete(r.Context(), uint(id)); err != nil {
		h.Log.Error("delete permission", "error", err)
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	perms, err := h.Svc.List(r.Context())
	if err != nil {
		h.Log.Error("list permissions", "error", err)
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, perms)
}
