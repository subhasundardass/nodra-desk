# nodra-desk

nodra-desk is a Go desktop and server application foundation. It uses Wails v3 with React and TypeScript for desktop, an independent HTTP API for browser/server deployments, Ent for type-safe persistence, SQLite for standalone use, and PostgreSQL for shared deployments.

```mermaid
flowchart LR
  React -->|Wails bindings| Desktop[Desktop adapter]
  React -->|HTTP JSON| HTTP[HTTP adapter]
  Desktop --> Jobs[Application services]
  HTTP --> Jobs
  Jobs --> Ent[Ent ORM]
  Ent --> SQLite
  Ent --> PostgreSQL
```

## Current scope

This repository was initialized from an empty workspace, so there was no existing product implementation or workflow to migrate. The current starter includes database configuration and connection wiring, Ent schemas for jobs, artifacts, settings, users, roles and sessions, a job service, an HTTP job API, a Wails desktop service, and a small React job queue. Artifact file operations, password/session flows, role authorization, background execution, and production migration execution still need their respective domain workflows before deployment.

## Requirements

- Go 1.26 or newer (required by the pinned Wails v3 release)
- Node.js 20 or newer
- pnpm 12.10.1 (Corepack can provide the pinned version)
- Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`)
- Wails v3 prerequisites for the target desktop platform
- Atlas CLI for versioned production schema migrations

## Development

```sh
cp config.example.yaml config.yaml
make frontend-install
make frontend-build
make test
```

The default config creates `./data/nodra-desk.db` and `./data/artifacts` as needed. SQLite uses the pure-Go `modernc.org/sqlite` driver, enables foreign keys, sets a busy timeout, and defaults to one connection to avoid desktop write contention. Configure `database.driver: postgres` and a DSN from environment/config for shared deployments; never commit credentials.

Environment variables use the `NODRA_DESK_` prefix and underscore-separated keys, for example `NODRA_DESK_DATABASE_DSN` and `NODRA_DESK_HTTP_ADDRESS`. `NODRA_DESK_CONFIG` selects a YAML file. `NODRA_DESK_HTTP_TOKEN` enables bearer-token protection for the starter API; without it the API is intended for loopback development only.

Run both the API and frontend together during development:

```sh
make dev
```

This reuses healthy API or Vite processes already on their default ports, starts any missing process, and waits for the API health check. To run them separately, start the HTTP API:

```sh
NODRA_DESK_CONFIG=config.yaml make server
```

Routes currently provided: `GET /healthz`, `GET /api/v1/jobs?limit=&offset=`, `POST /api/v1/jobs`, `GET /api/v1/jobs/{id}`, and `POST /api/v1/jobs/{id}/cancel`.

Run the frontend in a browser during development with `cd frontend && pnpm dev`. The Vite config proxies API requests to the local server.

For desktop development with frontend hot reload, run:

```sh
make desktop-dev
```

This builds the desktop dev binary, starts Vite on `127.0.0.1:5174`, and launches the desktop app against that dev server. Frontend edits refresh in the desktop window; restart the command after Go backend edits. Press Ctrl+C to stop the desktop app and Vite. The target sets `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` to work around Bubblewrap restrictions on this Ubuntu development machine.

Build the desktop executable without launching it:

```sh
make desktop-build
```

Launch it with `make desktop`. If WebKit reports a Bubblewrap/user-namespace permission error in a restricted environment, run `./build/nodra-desk` from a normal host session after building. See the [Wails Linux setup guide](https://v3.wails.io/quick-start/installation/) for platform requirements.

Wails v3 binding generation is done with `make generate`; generated files belong under `frontend/bindings/` and are excluded from version control. Frontend API access lives in `frontend/src/api.ts`, so application views call the same operations in desktop and HTTP modes.

## Code generation and schema changes

Ent schemas live in `ent/schema/`. Add a schema there, define fields/indexes/edges, then run `go run entgo.io/ent/cmd/ent generate ./ent/schema`. Services return application DTOs and should not expose Ent entities to frontend clients. Development auto migration is controlled by `database.auto_migrate`; production uses reviewed Atlas migration files under `migrations/` with auto migration disabled. See [migrations/README.md](migrations/README.md).

To add a module, define its service and domain-facing DTOs under `internal/modules/<module>`, put storage-specific operations behind a repository boundary, then expose the service through `internal/transport/desktop` and/or `internal/transport/http`. Desktop bindings should only adapt method calls and contexts. HTTP handlers should validate requests and translate service results; business rules belong in the shared service.

## Verification

`make test`, `make vet`, and `make frontend-build` cover local build checks. SQLite is the default for repeatable local development. PostgreSQL integration coverage and desktop packaging require a PostgreSQL test service and the platform's Wails build dependencies, respectively.

On Linux, Wails desktop builds require the GTK and WebKitGTK development packages for the selected Wails release. The HTTP server and frontend checks do not require those native libraries.
