package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

type shutdowner interface {
	Shutdown(context.Context) error
}

type App struct {
	server      *http.Server
	logger      *slog.Logger
	shutdowners []shutdowner
}

func New(server *http.Server, logger *slog.Logger, shutdowners ...shutdowner) *App {
	if logger == nil {
		logger = slog.Default()
	}
	return &App{server: server, logger: logger, shutdowners: shutdowners}
}

func (a *App) Run(ctx context.Context) error {
	done := make(chan error, 1)
	go func() {
		a.logger.Info("HTTP API listening", "address", a.server.Addr)
		done <- a.server.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		return a.shutdown()
	case err := <-done:
		if err == http.ErrServerClosed {
			return a.shutdown()
		}
		shutdownErr := a.shutdown()
		return errors.Join(err, shutdownErr)
	}
}

func (a *App) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var errs []error
	if err := a.server.Shutdown(ctx); err != nil {
		errs = append(errs, err)
	}
	for _, component := range a.shutdowners {
		if err := component.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (a *App) Close() error {
	var errs []error
	if err := a.server.Close(); err != nil {
		errs = append(errs, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, component := range a.shutdowners {
		if err := component.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
