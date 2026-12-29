# Nodra Desk

Nodra Desk is a Go-based, metadata-driven application framework for building business applications with a desktop client and an HTTP API. It is structured as a **modular monolith**: reusable framework capabilities live in the platform, while application-specific business functionality lives in independent application modules.

The repository currently provides:

- A Go application runtime shared by desktop and HTTP transports.
- DocType metadata and a metadata-driven document workspace.
- Document CRUD, list/search, Link-field lookup, and submit/cancel lifecycle operations.
- Database-backed user sessions and role-based DocType permissions.
- A Wails v3 desktop application and a standalone HTTP server.
- A background job engine, with a separate Jobs demo module.
- A Cobra-based `nodra` CLI for DocType generation/publication, database inspection, schema synchronization, diagnostics, and initial Administrator account setup/recovery.

## Technology

| Area                        | Technology                              |
| --------------------------- | --------------------------------------- |
| Backend                     | Go 1.26+                                |
| Persistence                 | Go structs and database/sql             |
| Databases                   | SQLite and PostgreSQL                   |
| Desktop                     | Wails v3                                |
| Frontend                    | React, TypeScript, Vite                 |
| Frontend libraries          | TanStack Router, Query, Form, and Table |
| Styling                     | Tailwind CSS and shared UI components   |
| CLI                         | Cobra                                   |
| Framework schema migrations | SQL framework schema                    |

The frontend is built as static assets and embedded into the desktop application. Desktop calls are exposed through generated Wails bindings; browser deployments use the Go HTTP API. Neither client contains a separate copy of the business runtime.

## Architecture

Nodra Desk follows a modular-monolith architecture. The desktop and HTTP transports are adapters around the same runtime; they do not own business rules.

![Nodra Desk Architecture](architecture.png)

```mermaid
flowchart TD
    UI[React + TypeScript frontend]
    UI --> Desktop[Wails transport]
    UI --> HTTP[HTTP transport]

    Desktop --> Runtime[Shared application runtime]
    HTTP --> Runtime

    Runtime --> Metadata[Metadata service]
    Runtime --> Documents[Document service]
    Runtime --> Registry[Resource registry]
    Runtime --> Methods[Method registry]
    Runtime --> Permissions[Permission service]
    Runtime --> Hooks[Hook registry]
    Runtime --> Jobs[Background job engine]
    Runtime --> Files[File service]
    Runtime --> Auth[Authentication service]

    Modules[Application modules] --> Metadata
    Modules --> Documents
    Modules --> Registry
    Modules --> Methods
    Modules --> Hooks

    Metadata --> DB[(SQL database)]
    Documents --> DB
    Jobs --> DB
```

### Repository layout

```text
.
├── cmd/
│   ├── desktop/                 # Wails desktop entry point
│   ├── server/                  # Standalone HTTP server
│   └── nodra/                   # Nodra CLI
├── frontend/
│   ├── src/
│   │   ├── api/                 # Shared API client and resource APIs
│   │   ├── components/          # Workspace, document and field UI
│   │   └── routes/              # Frontend routes
│   └── bindings/                # Generated Wails TypeScript bindings
├── internal/
│   ├── app/                     # Composition, runtime and module lifecycle
│   ├── config/                  # Application configuration
│   ├── infrastructure/
│   │   └── database/            # Database setup and SQL repositories
│   ├── modules/                 # Application-specific modules (e.g. Jobs)
│   └── transport/
│       ├── desktop/             # Wails-facing adapter
│       ├── http/                # HTTP API adapter
│       └── jobs/                # Transport-facing Jobs contract
├── platform/
│   ├── auth/                    # Users, password hashing and sessions
│   ├── documents/               # Document service and storage strategies
│   ├── hooks/                   # Application hook registry
│   ├── job/                     # Background job engine
│   ├── metadata/                # DocType definitions and publication
│   ├── methods/                 # Method registry and dispatch
│   ├── permissions/             # Role/resource permission evaluation
│   ├── registry/                # Resource registry
│   └── runtime/                 # Shared request execution
├── migrations/                  # SQL schema management guide
├── Makefile
└── config.example.yaml
```

## Core concepts

### DocTypes and metadata

A DocType is the metadata definition for an application resource. Its definition describes fields, module, permissions, and document behavior such as Single and Submittable.

Published DocTypes are loaded into a metadata snapshot during runtime initialization. Publishing a definition validates and stores a new metadata revision, then refreshes the in-memory snapshot. The CLI's `doctype publish` command does not itself synchronize the physical database schema; run `nodra db migrate` after publishing when the definition requires a schema change.

The Resources workspace lists published DocTypes and opens their document workspace. Child and virtual DocTypes are not presented as standalone resources.

### Document storage

Every published DocType uses its own physical table, named `tbl_<DocType>`. Child DocTypes also have their own physical tables and are persisted as physical records; there is no generic document table, generic repository, or JSON document fallback. System/framework tables are separate from application DocType tables and do not use the `tbl_` prefix.

### Runtime and methods

The runtime is the shared execution boundary for resource operations. It coordinates metadata, document operations, resource and method registries, permission evaluation, hooks, and the background job engine.

Document operations are addressed through qualified methods such as:

- `Customer.get`
- `Customer.create`
- `Customer.update`
- `Customer.delete`
- `Customer.submit`
- `Customer.cancel`

Application modules can register their own resources and methods. Platform resources are dispatched through the same `nodra.call(resource, method, args)` contract on desktop and HTTP. Registered platform resources include `Auth`, `Meta`, `Link`, `File`, and `BackgroundJob`; `Auth.login` is the only public method. All other calls require a valid session, and resource-specific permission checks remain in the runtime or method service.

### Application modules

Application-specific functionality belongs under:

```text
internal/modules/<module>
```

A module implements the module registration contract and can optionally provide initialization and shutdown hooks. The application composes modules through `ModuleContext`, which exposes the platform services and registries needed during registration.

Modules are initialized in registration order and shut down in reverse order. The HTTP and desktop transport packages do not directly depend on application modules; application adapters bridge application services to transport-facing contracts.

The Jobs module under `internal/modules/jobs` is demo application functionality. The background job engine under `platform/job` is a platform capability; these are separate responsibilities.

### Authentication and permissions

Authentication uses database-backed sessions. Passwords are hashed, session tokens are generated for clients, and only token hashes are persisted. Sessions are checked against the current user record and expire according to the session policy.

HTTP clients send the session token as a bearer token:

```http
Authorization: Bearer <session-token>
```

The server loads the authenticated user's roles from the database. Roles supplied by the frontend are not used as the source of authorization. DocType permissions are evaluated by the runtime for document operations.

## Documentation

Engineering documentation is maintained in [`docs/`](docs/README.md).

Start with these guides:

- [Platform and module standard](docs/platform-standard.md) — required frontend, backend, API, database, permission, and module conventions.
- [UI design system](docs/ui-design-system.md) — required standards for custom module UI and AI coding agents.
- [Application modules](docs/application-modules.md) — module registration and lifecycle.
- [Framework architecture](docs/architecture/framework.md) — current runtime and package boundaries.
- [Metadata architecture](docs/architecture/metadata.md) — DocTypes, fields, validation, and publication.
- [Storage architecture](docs/architecture/storage.md) — physical DocType tables and current compatibility limitations.
- [Development seeding](docs/development-seeding.md) — explicit TestDocument demo data.

The original framework plan and Phase 1 API description are retained as historical references; consult the current architecture and route implementation for actual behavior.

## Requirements

- Go 1.26 or newer.
- Node.js 20 or newer.
- pnpm 12.10.1.
- Wails v3 CLI and the native dependencies required by your operating system.

Install the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
```

## Getting started

Copy the example configuration:

```sh
cp config.example.yaml config.yaml
```

The example configuration uses SQLite and stores application data under `./data`:

```yaml
app:
  name: nodra-desk
  environment: development
  data_dir: ./data
http:
  address: 127.0.0.1:8080
database:
  driver: sqlite
  dsn: ./data/nodra-desk.db
  max_open_connections: 1
  max_idle_connections: 1
  auto_migrate: true
storage:
  driver: local
  path: ./data/artifacts
```

Install frontend dependencies:

```sh
make frontend-install
```

### Run the HTTP API and frontend

Start the API and Vite development server together:

```sh
make dev
```

Default development addresses:

- HTTP API: `http://127.0.0.1:8080`
- Frontend: `http://127.0.0.1:5173`
- Health check: `http://127.0.0.1:8080/healthz`

To run them separately:

```sh
NODRA_DESK_CONFIG=config.yaml make server
cd frontend && pnpm dev
```

### Run the desktop application

Start Wails with the frontend development server and hot reload:

```sh
make desktop-dev
```

Build and launch the desktop application:

```sh
make desktop-build
make desktop
```

Desktop builds require the native Wails platform dependencies. On Linux, install the GTK and WebKitGTK development packages required by the installed Wails release.

## HTTP API

The standalone server exposes these route groups:

| Method    | Route                                         | Purpose                                        |
| --------- | --------------------------------------------- | ---------------------------------------------- |
| GET       | `/healthz`                                    | Health check                                   |
| POST      | `/api/v1/auth/login`                          | Authenticate and create a session              |
| POST      | `/api/v1/auth/change-password`                | Change password and revoke the user's sessions |
| GET, POST | `/api/v1/background-jobs`                     | Legacy background-job endpoints                |
| GET       | `/api/v1/background-jobs/{id}`                | Legacy background-job lookup                   |
| POST      | `/api/v1/background-jobs/{id}/cancel`         | Legacy background-job cancellation             |
| POST      | `/api/v1/background-schedules`                | Legacy schedule creation                       |
| DELETE    | `/api/v1/background-schedules/{id}`           | Legacy schedule cancellation                   |
| GET       | `/api/v1/meta/doctypes`                       | List published DocTypes                        |
| GET       | `/api/v1/meta/doctypes/{name}`                | Get published DocType metadata                 |
| GET       | `/api/v1/meta/doctypes/catalog`               | List local DocType catalog entries             |
| POST      | `/api/v1/meta/doctypes/publish`               | Publish DocType metadata                       |
| POST      | `/api/v1/meta/doctypes/validate`              | Validate DocType metadata                      |
| POST      | `/api/v1/meta/doctypes/{name}/migration-plan` | Plan a DocType schema change                   |
| GET       | `/api/v1/links/{doctype}`                     | Legacy Link-field search                       |
| POST      | `/api/v1/methods/{method}`                    | Shared registered-method dispatch              |
| GET       | `/api/v1/documents/{doctype}`                 | List documents                                 |
| GET       | `/api/v1/documents/{doctype}/{name}`          | Get a document                                 |
| POST      | `/api/v1/documents/{doctype}`                 | Create a document                              |
| PUT       | `/api/v1/documents/{doctype}/{name}`          | Update a document                              |
| DELETE    | `/api/v1/documents/{doctype}/{name}`          | Delete a document                              |
| POST      | `/api/v1/documents/{doctype}/{name}/submit`   | Submit a document                              |
| POST      | `/api/v1/documents/{doctype}/{name}/cancel`   | Cancel a document                              |

Except for the public health check and login operation, application requests require bearer-session authentication. The preferred frontend contract is `POST /api/v1/methods/{resource.method}` with a JSON body containing `document` and `values`. The same registered method is used by the Wails desktop adapter. `Auth.login` is the only unauthenticated method; all other registered methods require a valid session. Legacy feature endpoints remain available for compatibility while clients migrate.

## Database and schema management

SQLite is the default for local development and standalone use. PostgreSQL can be selected in application configuration for shared deployments. Database settings are loaded from `config.yaml` and can be overridden using the `NODRA_DESK_` environment-variable prefix.

For example:

```sh
NODRA_DESK_CONFIG=config.yaml
NODRA_DESK_DATABASE_DSN=<database-dsn>
```

Do not commit database credentials or production connection strings.

### Framework SQL schema

Framework tables are defined in `internal/infrastructure/database/framework_schema.go`. The SQL migration creates missing framework tables for SQLite and PostgreSQL using `CREATE TABLE IF NOT EXISTS`. It does not drop, rename, or recreate existing tables.

The `database.auto_migrate` setting controls framework SQL schema creation during startup. Production deployments should disable automatic migration and run the explicit database setup/migration command during deployment.

### DocType schema synchronization

The CLI's `nodra db migrate` command ensures framework tables exist, then synchronizes physical tables, columns, and indexes for published DocTypes. It does not use an ORM or generated schema client. See [migrations/README.md](migrations/README.md) for the workflow.

## Nodra CLI

The standalone `nodra` CLI is built from `cmd/nodra`.

Build it:

```sh
make cli-build
```

The binary is created at `build/nodra`:

```sh
./build/nodra --help
```

Run a command through Make:

```sh
make cli CLI_ARGS="--help"
make cli CLI_ARGS="doctor"
make cli CLI_ARGS="doctype list"
```

Install it into `GOBIN` or `GOPATH/bin`:

```sh
make cli-install
```

### Commands

| Command                                                       | Description                                                |
| ------------------------------------------------------------- | ---------------------------------------------------------- |
| `nodra version`                                               | Print version, commit, and build date                      |
| `nodra generate doctype <Name>`                               | Generate a starter DocType JSON file                       |
| `nodra doctype validate <path>`                               | Validate a local DocType definition                        |
| `nodra doctype publish <path>`                                | Validate and publish a metadata revision                   |
| `nodra doctype list`                                          | List published DocTypes                                    |
| `nodra db status`                                             | Check database connectivity                                |
| `nodra db migrate`                                            | Synchronize published DocType tables, columns, and indexes |
| `nodra doctor`                                                | Run configuration and database diagnostics                 |
| `nodra admin create --email <email> --password-stdin`         | Create the first Administrator account                     |
| `nodra admin reset-password --email <email> --password-stdin` | Reset an existing Administrator account password           |

### Create or reset the Administrator account

Create the first Administrator account after configuring the application database. Build the CLI if you have not already:

```sh
make cli-build
```

First apply the framework database schema (and any published DocType changes):

```sh
./build/nodra db migrate --config config.yaml
```

Then read the password without echoing it or placing it in shell history, and pipe it to the CLI:

```sh
read -rsp "Administrator password: " ADMIN_PASSWORD
printf '\n'
printf '%s\n' "$ADMIN_PASSWORD" | ./build/nodra admin create --email admin@example.com --password-stdin --config config.yaml
unset ADMIN_PASSWORD
```

The command reads the password from standard input and requires at least 8 characters. It stores only an Argon2id password hash, creates or reuses the `Administrator` role, and refuses to create an account if any user already exists. Run `nodra db migrate` first so the framework tables are present. The command deliberately does not create a second Administrator through the initial-setup path.

If the Administrator account already exists and you need to recover access, reset its password:

```sh
read -rsp "New Administrator password: " ADMIN_PASSWORD
printf '\n'
printf '%s\n' "$ADMIN_PASSWORD" | ./build/nodra admin reset-password --email admin@example.com --password-stdin --config config.yaml
unset ADMIN_PASSWORD
```

The reset command only targets an existing user assigned to the `Administrator` role. It updates the password hash and revokes all sessions for that account, requiring it to sign in again. It does not print or store the supplied password.

Both commands accept `--config`. If omitted, the CLI uses `NODRA_DESK_CONFIG` or the application's default configuration lookup. `--password-stdin` is mandatory; passwords are never accepted as command-line flag values. The reset operation is limited to an existing user who already has the `Administrator` role, updates the password hash, and deletes that user's active sessions so they must sign in again. These commands do not alter frontend/UI files or grant Administrator access to an existing non-Administrator user.

### Generate, validate, and publish a DocType

Generate a definition:

```sh
nodra generate doctype Customer
```

By default, the file is created at `doctypes/custom/Customer/doctype.json`. Specify a module, description, or output path:

```sh
nodra generate doctype Customer \
  --module CRM \
  --description "Customer records" \
  --output doctypes/crm/Customer/doctype.json
```

Validate the local definition:

```sh
nodra doctype validate doctypes/crm/Customer/doctype.json
```

Publish it to the configured database:

```sh
nodra doctype publish doctypes/crm/Customer/doctype.json
```

Publishing stores a metadata revision. Synchronize the corresponding DocType schema afterward:

```sh
nodra db migrate
```

List published definitions:

```sh
nodra doctype list
nodra doctype list --module CRM
nodra doctype list --format json
```

Database-related commands accept `--config`. If omitted, the CLI checks `NODRA_DESK_CONFIG` and then the application's default configuration lookup.

```sh
nodra doctor --config config.yaml
nodra db status --config config.yaml
nodra doctype list --config config.yaml
nodra db migrate --config config.yaml
```

## Development and verification

Useful Make targets:

| Target                  | Purpose                                             |
| ----------------------- | --------------------------------------------------- |
| `make generate`         | Regenerate Wails TypeScript bindings                |
| `make bindings`         | Regenerate Wails TypeScript bindings                |
| `make frontend-install` | Install frontend dependencies                       |
| `make frontend-build`   | Generate bindings and build/type-check the frontend |
| `make test`             | Run Go tests                                        |
| `make vet`              | Run `go vet ./...`                                  |
| `make server-build`     | Build the standalone HTTP server                    |
| `make desktop-build`    | Build the Wails desktop application                 |
| `make cli-build`        | Build the CLI                                       |

Run the main checks:

```sh
make test
make vet
make frontend-build
make server-build
```

A desktop build additionally requires the operating-system dependencies for Wails:

```sh
make desktop-build
```

# Create Admin

read -rsp "Administrator password: " ADMIN_PASSWORD
echo
printf '%s\n' "$ADMIN_PASSWORD" | make cli CLI_ARGS="admin create --email admin@example.com --password-stdin"
unset ADMIN_PASSWORD
