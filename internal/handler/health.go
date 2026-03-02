package handler

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/logger"
)

type HealthHandler struct {
	DB    *gorm.DB
	Cache cache.Cache
	Log   logger.Logger
}

func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	if err := writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		h.Log.Error("failed to write response", "error", err)
	}
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	checks := map[string]string{}

	sqlDB, err := h.DB.DB()
	if err != nil {
		checks["database"] = err.Error()
	} else if err := sqlDB.PingContext(r.Context()); err != nil {
		checks["database"] = err.Error()
	} else {
		checks["database"] = "ok"
	}

	if err := h.Cache.Ping(r.Context()); err != nil {
		checks["redis"] = err.Error()
	} else {
		checks["redis"] = "ok"
	}

	status := http.StatusOK
	if checks["database"] != "ok" || checks["redis"] != "ok" {
		status = http.StatusServiceUnavailable
	}

	if err := writeJSON(w, status, map[string]any{"status": statusText(status), "checks": checks}); err != nil {
		h.Log.Error("failed to write response", "error", err)
	}
}

func statusText(code int) string {
	if code == http.StatusOK {
		return "ok"
	}
	return "unavailable"
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}
