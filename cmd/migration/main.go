package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/pressly/goose/v3"

	"github.com/Abhishek2095/interview/internal/platform/config"
	"github.com/Abhishek2095/interview/internal/platform/database"
	"github.com/Abhishek2095/interview/pkg/logger"
	slogimpl "github.com/Abhishek2095/interview/pkg/logger/slog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	appLog := slogimpl.New(cfg.Logger.Level)

	if err := run(cfg, appLog); err != nil {
		appLog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

func run(cfg *config.Config, appLog logger.Logger) error {
	db, err := database.NewMySQL(context.Background(), &cfg.Database, appLog)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := database.SQLDB(db)
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			appLog.Error("failed to close database", "error", err)
		}
	}()

	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("usage: migration <command>")
		fmt.Println("commands: up, down, status, reset, version")
		return errors.New("no command specified")
	}

	command := args[0]
	cmdArgs := args[1:]

	if err := goose.RunWithOptionsContext(context.Background(), command, sqlDB, cfg.Migrations.Dir, cmdArgs, goose.WithAllowMissing()); err != nil {
		return fmt.Errorf("migration %s: %w", command, err)
	}

	return nil
}
