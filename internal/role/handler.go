package role

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Abhishek2095/interview/pkg/logger"
	"gorm.io/gorm"
)

type Handler struct {
	Svc RoleService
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

func NewHandler(svc RoleService, log logger.Logger) *Handler {
	return &Handler{Svc: svc, Log: log}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var role Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	if err := h.Svc.Create(r.Context(), &role); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, role)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	role, err := h.Svc.GetByID(r.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, role)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	var role Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	role.ID = uint(id)
	if err := h.Svc.Update(r.Context(), &role); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, role)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	if err := h.Svc.Delete(r.Context(), uint(id)); err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	roles, err := h.Svc.List(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, roles)
}

func (h *Handler) AddAccess(w http.ResponseWriter, r *http.Request) {
	roleID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	var access RoleAccess
	if err := json.NewDecoder(r.Body).Decode(&access); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	access.RoleID = uint(roleID)
	if err := h.Svc.AddAccess(r.Context(), &access); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, access)
}

func (h *Handler) RemoveAccess(w http.ResponseWriter, r *http.Request) {
	roleID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	var body struct {
		AccessID   uint       `json:"access_id"`
		AccessType AccessType `json:"access_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	if err := h.Svc.RemoveAccess(r.Context(), uint(roleID), body.AccessID, body.AccessType); err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetAccess(w http.ResponseWriter, r *http.Request) {
	roleID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}
	accesses, err := h.Svc.GetAccess(r.Context(), uint(roleID))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, accesses)
}
