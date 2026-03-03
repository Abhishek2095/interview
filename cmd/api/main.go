package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Abhishek2095/interview/internal/platform/config"
	"github.com/Abhishek2095/interview/internal/platform/database"
	"github.com/Abhishek2095/interview/internal/platform/server"
	cacheredis "github.com/Abhishek2095/interview/pkg/cache/redis"
	"github.com/Abhishek2095/interview/pkg/logger"
	slogimpl "github.com/Abhishek2095/interview/pkg/logger/slog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	appLog := newLogger(cfg.Logger)
	appLog.Info("starting application", "app", cfg.App.Name, "env", cfg.App.Env)

	db, err := database.NewMySQL(context.Background(), &cfg.Database, appLog)
	if err != nil {
		appLog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}

	c, err := cacheredis.New(cfg.Redis, appLog)
	if err != nil {
		appLog.Error("failed to connect redis", "error", err)
		os.Exit(1)
	}

	router := server.NewRouter(appLog, db, c)
	srv := server.New(cfg.Server, router, appLog)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		appLog.Error("server error", "error", err)
	}

	// Cleanup
	if sqlDB, err := database.SQLDB(db); err == nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			appLog.Error("failed to close database", "error", closeErr)
		}
	} else {
		appLog.Error("failed to get sql.DB for cleanup", "error", err)
	}
	if err := c.Close(); err != nil {
		appLog.Error("failed to close cache", "error", err)
	}

	appLog.Info("application stopped")
}

func newLogger(cfg config.LoggerConfig) logger.Logger {
	switch cfg.Type {
	case "slog", "":
		return slogimpl.New(cfg.Level)
	default:
		log.Fatalf("unknown logger type: %s", cfg.Type)
		return nil
	}
}
