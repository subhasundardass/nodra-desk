package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type App struct {
	server *http.Server
	logger *slog.Logger
}

func New(server *http.Server, logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.Default()
	}

	return &App{
		server: server,
		logger: logger,
	}
}

func (a *App) Run(ctx context.Context) error {
	done := make(chan error, 1)

	go func() {
		a.logger.Info("HTTP API listening", "address", a.server.Addr)
		done <- a.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		return a.server.Shutdown(shutdownCtx)

	case err := <-done:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

func (a *App) Close() error {
	return a.server.Close()
}
