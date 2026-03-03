package resource

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/pkg/logger"
)

type Handler struct {
	Svc ResourceService
	Log logger.Logger
}

func NewHandler(svc ResourceService, log logger.Logger) *Handler {
	return &Handler{Svc: svc, Log: log}
}

type errResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var resource Resource
	if err := json.NewDecoder(r.Body).Decode(&resource); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	if err := h.Svc.Create(r.Context(), &resource); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, resource)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	resource, err := h.Svc.GetByID(r.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: "resource not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resource)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	var resource Resource
	if err := json.NewDecoder(r.Body).Decode(&resource); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	resource.ID = uint(id)

	if err := h.Svc.Update(r.Context(), &resource); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: "resource not found"})
			return
		}
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resource)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "invalid id"})
		return
	}

	if err := h.Svc.Delete(r.Context(), uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, errResponse{Error: "resource not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	resources, err := h.Svc.List(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resources)
}
