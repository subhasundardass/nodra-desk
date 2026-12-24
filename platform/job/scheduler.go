package job

import (
	"context"
	"log/slog"
	"time"
)

func (e *Engine) scheduler(ctx context.Context) {
	ticker := time.NewTicker(e.config.PollInterval)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil {
			dispatched, err := e.store.DispatchDueSchedule(ctx)
			if err != nil {
				if ctx.Err() == nil {
					slog.Error("dispatch scheduled job", "error", err)
				}
				break
			}
			if !dispatched {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
