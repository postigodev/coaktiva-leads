package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/akumagamer123/coaktiva-leads/internal/config"
	"github.com/akumagamer123/coaktiva-leads/internal/httpapi"
	"github.com/akumagamer123/coaktiva-leads/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	dbStore, err := store.Open(context.Background(), cfg)
	if err != nil {
		logger.Error("failed to open store", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := dbStore.Close(); err != nil {
			logger.Error("failed to close store", "error", err)
		}
	}()

	addr := fmt.Sprintf(":%s", cfg.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: httpapi.NewRouter(),
	}

	logger.Info("starting server",
		"app_env", cfg.AppEnv,
		"addr", addr,
		"base_url", cfg.BaseURL,
		"dry_run", cfg.DryRun,
	)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
