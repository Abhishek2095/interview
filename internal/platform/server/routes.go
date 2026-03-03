package server

import (
	"context"
	"net/http"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/group"
	"github.com/Abhishek2095/interview/internal/platform/middleware"
	"github.com/Abhishek2095/interview/internal/transaction"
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

	// User: repo → service → handler
	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc, log)
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users/{id}", userHandler.Get)
	mux.HandleFunc("PUT /users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /users/{id}", userHandler.Delete)

	// Group: repo → service → handler
	groupRepo := group.NewRepository(db)
	groupSvc := group.NewService(groupRepo)
	groupHandler := group.NewHandler(groupSvc, log)
	mux.HandleFunc("POST /groups", groupHandler.Create)
	mux.HandleFunc("GET /groups", groupHandler.List)
	mux.HandleFunc("GET /groups/{id}", groupHandler.Get)
	mux.HandleFunc("PUT /groups/{id}", groupHandler.Update)
	mux.HandleFunc("DELETE /groups/{id}", groupHandler.Delete)

	// Transaction: repo → orchestrator as TransactionCreator → service → handler
	txnRepo := transaction.NewRepository(db)

	orchestrator := app.NewOrchestrator(
		&userValidatorAdapter{svc: userSvc},
		&groupValidatorAdapter{svc: groupSvc},
		&transactionRepoAdapter{repo: txnRepo},
		log,
	)

	txnSvc := transaction.NewService(txnRepo, orchestrator)
	txnHandler := transaction.NewHandler(txnSvc, log)

	mux.HandleFunc("POST /transactions", txnHandler.Create)
	mux.HandleFunc("GET /transactions", txnHandler.List)
	mux.HandleFunc("GET /transactions/{id}", txnHandler.Get)
	mux.HandleFunc("PUT /transactions/{id}", txnHandler.Update)
	mux.HandleFunc("DELETE /transactions/{id}", txnHandler.Delete)

	return middleware.Chain(mux,
		middleware.Recovery(log),
		middleware.RequestLogger(log),
	)
}

// userValidatorAdapter adapts user.UserService to app.UserValidator.
type userValidatorAdapter struct {
	svc user.UserService
}

func (a *userValidatorAdapter) GetByID(ctx context.Context, id string) error {
	_, err := a.svc.GetByID(ctx, id)
	return err
}

// groupValidatorAdapter adapts group.GroupService to app.GroupValidator.
type groupValidatorAdapter struct {
	svc group.GroupService
}

func (a *groupValidatorAdapter) GetByID(ctx context.Context, id string) (*app.GroupInfo, error) {
	g, err := a.svc.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	members := make([]string, len(g.Members))
	for i := range g.Members {
		members[i] = g.Members[i].UserID
	}
	return &app.GroupInfo{
		ID:      g.ID,
		Members: members,
	}, nil
}

// transactionRepoAdapter adapts transaction.TransactionRepository to app.TransactionRepo.
type transactionRepoAdapter struct {
	repo transaction.TransactionRepository
}

func (a *transactionRepoAdapter) Create(ctx context.Context, txn *transaction.Transaction) error {
	return a.repo.Create(ctx, txn)
}
