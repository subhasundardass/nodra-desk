# Background jobs

This package provides a platform-owned durable background execution engine, separate from application modules and HTTP transport.

## Features

- Persistent jobs in the primary SQLite or PostgreSQL database.
- Named handler registry; only registered handlers can be enqueued.
- Concurrent workers, queue names, priority ordering and delayed execution.
- Configurable timeouts, maximum attempts and exponential retry backoff.
- Worker leases and lease renewal so crashed workers do not permanently strand jobs.
- Cooperative cancellation for running handlers and immediate cancellation for queued jobs.
- Recurring interval schedules persisted in the database.
- Graceful worker and scheduler shutdown.

## Setup

Construct a `Store` with the shared SQL database and dialect, run its migration, register handlers, and start the engine:

```go
store, err := job.NewStore(db.SQLDB(), db.Dialect())
if err != nil { return err }
if err := store.Migrate(ctx); err != nil { return err }

engine, err := job.NewEngine(store, nil, job.Config{Concurrency: 4})
if err != nil { return err }
if err := engine.Register("reports.generate", func(ctx context.Context, payload job.Payload) (job.Result, error) {
    // Perform work and honor ctx cancellation.
    return job.Result{"generated": true}, nil
}); err != nil { return err }
if err := engine.Start(ctx); err != nil { return err }

// Delayed one-off work:
_, err = engine.Enqueue(ctx, "reports.generate", job.Payload{"report_id": "R-42"},
    job.EnqueueOptions{RunAt: time.Now().Add(time.Minute)})

// Recurring work:
_, err = engine.ScheduleEvery(ctx, "reports.generate", job.Payload{"report_id": "R-42"},
    time.Hour, job.EnqueueOptions{})

// During shutdown:
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
return engine.Shutdown(shutdownCtx)
```

## Delivery guarantees

Execution is **at least once**, not exactly once. A process can lose its lease after a crash or database outage and the job can be executed again. Handlers must be idempotent; use application-level idempotency keys for external side effects.

Delayed jobs use `EnqueueOptions.RunAt`. Recurring schedules use fixed intervals; missed intervals are coalesced into one run after restart rather than replayed in a burst. Schedule intervals must be at least one second.

## Current boundaries

The engine is a platform package and is not yet wired into the legacy `internal/modules/jobs` HTTP endpoints or application startup. Cron expressions, rate limiting, job middleware, dead-letter replay and multi-queue worker isolation remain separate integration work; this package does not claim those capabilities.
