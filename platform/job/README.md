# Background jobs

The `platform/job` package provides a platform-owned durable background execution engine. The engine is created and attached to the shared runtime by the application composition layer in `internal/app`.

The job engine is platform infrastructure. The current `ModuleContext` does not expose it directly; do not assume application modules can access a `ModuleContext.Jobs` field.

## Capabilities

- Persistent jobs stored in the primary SQLite or PostgreSQL database.
- Named handler registry; only registered handlers can be enqueued.
- Concurrent workers, queue names, priority ordering, and delayed execution.
- Configurable timeouts, maximum attempts, and exponential retry backoff.
- Worker leases and lease renewal so abandoned jobs can be reclaimed.
- Cooperative cancellation for running handlers and cancellation for queued jobs.
- Persisted recurring interval schedules.
- Graceful worker and scheduler shutdown.

## Core API

The engine exposes operations such as:

- `Register(name, handler)`
- `Enqueue(ctx, name, payload, options)`
- `ScheduleEvery(ctx, name, payload, interval, options)`
- `CancelSchedule(ctx, id)`
- `Get(ctx, id)`
- `List(ctx, limit, offset, status)`
- `Cancel(ctx, id)`
- `Start(ctx)`
- `Shutdown(ctx)`

Handlers receive a context and a payload. They should honor cancellation, bound their work, and return errors for retryable failures.

## Delivery guarantees

Execution is **at least once**, not exactly once. A process can lose its lease after a crash or database outage and the job may execute again. Handlers must be idempotent. Use application-level idempotency keys for external side effects.

Delayed jobs use `EnqueueOptions.RunAt`. Recurring schedules use fixed intervals; missed intervals are coalesced into one run after restart rather than replayed in a burst. Schedule intervals must be at least one second.

## Composition and lifecycle

The application composition layer creates the job store using the shared SQL database and dialect, runs the job-store migration, constructs the engine, and attaches it to the runtime. The server composition decides whether to start workers. Runtime shutdown stops the job engine before running the registered module shutdown hook.

Do not create another job store or engine inside an application module.

## HTTP API

The HTTP server exposes endpoints under:

- `/api/v1/background-jobs` for listing, enqueueing, inspecting, and cancelling jobs.
- `/api/v1/background-schedules` for creating and cancelling recurring interval schedules.

These routes are transport adapters over the shared engine. Authentication and authorization behavior must be checked in the HTTP middleware/route implementation before exposing endpoints publicly.

The older `/api/v1/jobs` endpoints are a separate compatibility API backed by the legacy Jobs module; they are not the same thing as the platform background job engine.

## Current limitations

- Recurring schedules use fixed intervals, not cron expressions.
- Queue names are persisted, but workers currently share the configured worker pool rather than isolated per-queue pools.
- Delivery is at least once.
- Rate limiting, cron expressions, and a general dead-letter replay workflow are not part of the current engine contract.
