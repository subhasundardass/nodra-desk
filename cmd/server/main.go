package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	dbmetadata "github.com/incurl/nodra-desk/internal/infrastructure/database/metadata"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load(os.Getenv("NODRA_DESK_CONFIG"))
	if err != nil {
		logger.Error("configuration failed", "error", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	db, err := database.Open(ctx, cfg)
	if err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	token := os.Getenv("NODRA_DESK_HTTP_TOKEN")

	host, _, splitErr := net.SplitHostPort(cfg.HTTP.Address)
	if splitErr != nil {
		logger.Error("invalid HTTP address", "error", splitErr)
		os.Exit(1)
	}

	ip := net.ParseIP(host)
	loopback := host == "localhost" || (ip != nil && ip.IsLoopback())

	if !loopback && token == "" {
		logger.Error("NODRA_DESK_HTTP_TOKEN is required when binding outside loopback")
		os.Exit(1)
	}

	jobService := jobs.NewService(entjobs.New(db.Client()))

	docTypeService, err := platformmetadata.NewService(
		ctx,
		dbmetadata.New(db.Client()),
	)
	if err != nil {
		logger.Error("DocType metadata startup failed", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           httptransport.New(jobService, docTypeService, token, logger).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	done := make(chan error, 1)

	go func() {
		logger.Info("HTTP API listening", "address", srv.Addr)
		done <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, stop := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer stop()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("HTTP shutdown failed", "error", err)
		}

	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped", "error", err)
			os.Exit(1)
		}
	}
}
