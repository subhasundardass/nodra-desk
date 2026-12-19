package job

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

func (e *Engine) worker(ctx context.Context) {
	ticker := time.NewTicker(e.config.PollInterval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		owner, err := randomID()
		if err == nil {
			j, claimed, claimErr := e.store.Claim(ctx, "", owner, e.config.LeaseDuration)
			if claimErr != nil {
				if ctx.Err() == nil {
					slog.Warn("claim background job", "error", claimErr)
				}
			} else if claimed {
				e.execute(ctx, j, owner)
				continue
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Engine) execute(parent context.Context, j Job, owner string) {
	handler, ok := e.registry.Resolve(j.Name)
	if !ok {
		_ = e.store.Fail(context.Background(), j.ID, owner, ErrNoHandler.Error(), 0)
		return
	}
	ctx, cancel := context.WithTimeout(parent, j.Timeout)
	defer cancel()
	heartbeatDone := make(chan struct{})
	heartbeatStopped := make(chan struct{})
	go func() { defer close(heartbeatStopped); e.heartbeat(ctx, j, owner, cancel, heartbeatDone) }()
	result, runErr := handler(ctx, j.Payload)
	close(heartbeatDone)
	<-heartbeatStopped
	if ctx.Err() != nil && runErr == nil {
		runErr = ctx.Err()
	}
	if runErr != nil {
		if errors.Is(runErr, context.Canceled) && parent.Err() != nil {
			return
		}
		delay := retryDelay(e.config.RetryBaseDelay, e.config.RetryMaxDelay, j.Attempts)
		if err := e.store.Fail(context.Background(), j.ID, owner, runErr.Error(), delay); err != nil {
			slog.Error("persist background job failure", "job_id", j.ID, "error", err)
		}
		return
	}
	if err := e.store.Complete(context.Background(), j.ID, owner, result); err != nil {
		slog.Error("persist background job result", "job_id", j.ID, "error", err)
	}
}

func (e *Engine) heartbeat(ctx context.Context, j Job, owner string, cancel context.CancelFunc, done <-chan struct{}) {
	interval := e.config.LeaseDuration / 3
	if interval < time.Second {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			renewCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			renewed, cancelled, err := e.store.RenewLease(renewCtx, j.ID, owner, e.config.LeaseDuration)
			stop()
			if err != nil {
				slog.Warn("renew background job lease", "job_id", j.ID, "error", err)
				continue
			}
			if !renewed || cancelled {
				cancel()
				return
			}
		}
	}
}
