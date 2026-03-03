package server

import (
	"net/http"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/platform/middleware"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/logger"
)

func NewRouter(log logger.Logger, db *gorm.DB, c cache.Cache) http.Handler {
	mux := http.NewServeMux()

	// Health
	health := &HealthHandler{DB: db, Cache: c, Log: log}
	mux.HandleFunc("GET /live", health.Live)
	mux.HandleFunc("GET /ready", health.Ready)

	// Users
	users := user.NewHandler(user.NewUserRepository(db), log)
	mux.HandleFunc("GET /users", users.List)
	mux.HandleFunc("POST /users", users.Create)
	mux.HandleFunc("GET /users/{id}", users.Get)
	mux.HandleFunc("PUT /users/{id}", users.Update)
	mux.HandleFunc("DELETE /users/{id}", users.Delete)

	return middleware.Chain(mux,
		middleware.Recovery(log),
		middleware.RequestLogger(log),
	)
}
