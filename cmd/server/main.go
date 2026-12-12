package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/incurl/nodra-desk/internal/app"
	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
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

	host, _, err := net.SplitHostPort(cfg.HTTP.Address)
	if err != nil {
		logger.Error("invalid HTTP address", "error", err)
		os.Exit(1)
	}

	ip := net.ParseIP(host)
	loopback := host == "localhost" || (ip != nil && ip.IsLoopback())

	token := os.Getenv("NODRA_DESK_HTTP_TOKEN")
	if !loopback && token == "" {
		logger.Error("NODRA_DESK_HTTP_TOKEN is required when binding outside loopback")
		os.Exit(1)
	}

	server, err := app.NewServices(ctx, db, token, logger)
	if err != nil {
		logger.Error("application services startup failed", "error", err)
		os.Exit(1)
	}

	server.Addr = cfg.HTTP.Address

	application := app.New(server, logger)

	if err := application.Run(ctx); err != nil &&
		!errors.Is(err, context.Canceled) {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}
