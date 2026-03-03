package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/pkg/logger"
)

var validate = validator.New()

// validationErrors extracts field-level messages from validator errors.
func validationErrors(err error) map[string]string {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}
	out := make(map[string]string, len(ve))
	for _, fe := range ve {
		out[fe.Field()] = fe.Tag()
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// Handler provides HTTP handlers for User CRUD operations.
type Handler struct {
	Repo UserRepository
	Log  logger.Logger
}

// NewHandler creates a Handler wired to the given repository and logger.
func NewHandler(repo UserRepository, log logger.Logger) *Handler {
	return &Handler{Repo: repo, Log: log}
}

func (h *Handler) respond(w http.ResponseWriter, status int, v any) {
	if err := writeJSON(w, status, v); err != nil {
		h.Log.Error("failed to write response", "error", err)
	}
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   uint   `json:"age"`
}

type updateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   uint   `json:"age"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respond(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	u := &User{Name: req.Name, Email: req.Email, Age: req.Age}
	if err := validate.Struct(u); err != nil {
		h.respond(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validationErrors(err),
		})
		return
	}

	if err := h.Repo.Create(r.Context(), u); err != nil {
		h.Log.Error("failed to create user", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.respond(w, http.StatusCreated, u)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		h.respond(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	u, err := h.Repo.GetByID(r.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			h.respond(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		h.Log.Error("failed to get user", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.respond(w, http.StatusOK, u)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		h.respond(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	u, err := h.Repo.GetByID(r.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			h.respond(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		h.Log.Error("failed to get user", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respond(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	u.Name = req.Name
	u.Email = req.Email
	u.Age = req.Age

	if err := validate.Struct(u); err != nil {
		h.respond(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation failed",
			"fields": validationErrors(err),
		})
		return
	}

	if err := h.Repo.Update(r.Context(), u); err != nil {
		h.Log.Error("failed to update user", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.respond(w, http.StatusOK, u)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		h.respond(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	if err := h.Repo.Delete(r.Context(), uint(id)); err != nil {
		h.Log.Error("failed to delete user", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.respond(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.Repo.List(r.Context())
	if err != nil {
		h.Log.Error("failed to list users", "error", err)
		h.respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.respond(w, http.StatusOK, users)
}
