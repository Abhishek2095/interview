package group

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishek2095/interview/internal/platform/respond"
	"github.com/Abhishek2095/interview/pkg/logger"
)

type Handler struct {
	svc GroupService
	log logger.Logger
}

func NewHandler(svc GroupService, log logger.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

type createRequest struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

type updateRequest struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	g, err := h.svc.Create(r.Context(), CreateInput(req))
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusCreated, g)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	groups, err := h.svc.List(r.Context())
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, groups)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	g, err := h.svc.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, g)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	g, err := h.svc.Update(r.Context(), r.PathValue("id"), UpdateInput(req))
	if err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, g)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		respond.Error(w, err, h.log)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{"message": "group deleted"})
}
