package server

import (
	"net/http"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/handler"
	"github.com/Abhishek2095/interview/internal/middleware"
	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/logger"
)

func NewRouter(log logger.Logger, db *gorm.DB, c cache.Cache) http.Handler {
	mux := http.NewServeMux()

	health := &handler.HealthHandler{DB: db, Cache: c, Log: log}
	mux.HandleFunc("GET /live", health.Live)
	mux.HandleFunc("GET /ready", health.Ready)

	return middleware.Chain(mux,
		middleware.Recovery(log),
		middleware.RequestLogger(log),
	)
}
