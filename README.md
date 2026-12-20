# Nodra Desk

Nodra Desk is a Go application framework for building metadata-driven desktop and server applications.

It uses:

- **Go** for application and platform services.
- **TanStack Start, React, and TypeScript** for the frontend.
- **Wails v3** to package the frontend as a native desktop application.
- **HTTP** for browser and server-based clients.
- **Ent ORM** for type-safe database access.
- **SQLite** for standalone installations.
- **PostgreSQL** for shared deployments.

The frontend uses TanStack Start in SPA mode. It is built as static assets, so the Wails desktop application does not need a separate Node.js SSR process. The frontend communicates with the Go application through Wails bindings on desktop and the Go HTTP API in browser deployments.

Desktop and HTTP transports use the same application runtime. Business operations, resource registration, method dispatch, and permission validation are handled by the platform rather than duplicated across transports.

## Architecture

```mermaid
flowchart TD
    React[TanStack Start + React]

    React --> Desktop[Wails Desktop Transport]
    React --> HTTP[HTTP Transport]

    Desktop --> Runtime[Shared Runtime]
    HTTP --> Runtime

    Runtime --> Methods[Method Registry]
    Runtime --> Resources[Resource Registry]
    Runtime --> Permissions[Permission Service]
    Runtime --> Documents[Document Service]
    Runtime --> Metadata[Metadata Service]
    Runtime --> Hooks[Hook Registry]

    Methods --> Modules[Application Modules]
    Documents --> Ent[Ent ORM]
    Metadata --> Ent
    Modules --> Ent

    Ent --> SQLite
    Ent --> PostgreSQL
```

## Project structure

```text
.
├── cmd/
│   ├── desktop/             # Wails desktop entry point
│   └── server/              # HTTP server entry point
│
├── ent/
│   └── schema/              # Ent database schemas
│
├── frontend/
│   ├── src/                 # TanStack Start routes and React components
│   └── bindings/             # Generated Wails bindings
│
├── internal/
│   ├── app/                 # Application initialization
│   │
│   ├── config/              # Application configuration
│   │
│   ├── infrastructure/
│   │   └── database/        # Database infrastructure
│   │
│   ├── modules/             # Application-specific modules
│   │
│   ├── platform/            # Framework capabilities
│   │   ├── auth/
│   │   ├── documents/
│   │   ├── hooks/
│   │   ├── metadata/
│   │   ├── methods/
│   │   ├── permissions/
│   │   ├── registry/
│   │   └── runtime/
│   │
│   └── transport/
│       ├── desktop/         # Wails adapter
│       └── http/            # HTTP adapter
│
├── migrations/              # Versioned database migrations
└── Makefile
```

## Core concepts

### Runtime

The runtime is the shared execution layer of Nodra Desk.

It coordinates:

- Resource registration.
- Method registration and dispatch.
- Metadata services.
- Document operations.
- Permission validation.
- Application hooks.

Both desktop and HTTP transports call the same runtime.

The runtime is initialized through:

```go
runtimeService, err := app.NewRuntime(ctx, db)
if err != nil {
    return err
}
```

### Resources and methods

Resources represent registered application DocTypes.

Methods represent operations that can be executed against those resources.

Standard document operations include:

- `get`
- `create`
- `update`
- `delete`
- `submit`
- `cancel`

Application-defined methods can also be registered with handlers.

### Metadata

DocType definitions describe application resources and their fields, permissions, and other metadata.

Published, non-child, non-virtual DocTypes are registered as runtime resources during initialization.

Ent provides the persistence layer for metadata and application documents.

### Authentication and permissions

Nodra Desk uses database-backed sessions.

Authentication validates the session token and retrieves the current user and assigned roles from the database.

The desktop adapter does not trust role information supplied by the frontend. It derives roles from the authenticated session before calling the runtime.

Permissions are evaluated by the runtime using the authenticated user's roles and the resource's permission definitions.

### Application modules

Application-specific functionality belongs under:

```text
internal/modules/<module>
```

Modules can register resources, methods, services, and handlers without making their business logic part of the universal platform.

The Jobs module currently serves as a demonstration of application-specific functionality. It is not part of the Nodra Desk core.

## Requirements

- Go 1.26 or newer.
- Node.js 20 or newer.
- pnpm 12.10.1.
- Wails v3 CLI.
- Wails v3 platform prerequisites.
- Atlas CLI for versioned production schema migrations.

Install the Wails CLI:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
```

## Development

Copy the example configuration:

```sh
cp config.example.yaml config.yaml
```

Install frontend dependencies and build:

```sh
make frontend-install
make frontend-build
```

Run tests:

```sh
make test
```

Run the HTTP API and frontend together:

```sh
make dev
```

The API is available at:

```text
http://127.0.0.1:8080
```

The frontend is available at:

```text
http://127.0.0.1:5173
```

Run the HTTP server separately:

```sh
NODRA_DESK_CONFIG=config.yaml make server
```

Run the frontend separately:

```sh
cd frontend
pnpm dev
```

### Desktop development

Start the desktop application with frontend hot reload:

```sh
make desktop-dev
```

Build the desktop executable:

```sh
make desktop-build
```

Launch the desktop application:

```sh
make desktop
```

The desktop build requires the native Wails dependencies for the target operating system.

## HTTP API

The current HTTP transport provides the following routes.

| Method | Route                                         | Purpose                   |
| ------ | --------------------------------------------- | ------------------------- |
| GET    | `/healthz`                                    | Health check              |
| POST   | `/api/v1/auth/login`                          | Authenticate              |
| POST   | `/api/v1/auth/change-password`                | Change password           |
| GET    | `/api/v1/jobs`                                | List demo jobs            |
| POST   | `/api/v1/jobs`                                | Create demo job           |
| GET    | `/api/v1/jobs/{id}`                           | Get demo job              |
| POST   | `/api/v1/jobs/{id}/cancel`                    | Cancel demo job           |
| GET    | `/api/v1/meta/doctypes`                       | List DocTypes             |
| GET    | `/api/v1/meta/doctypes/{name}`                | Get DocType metadata      |
| POST   | `/api/v1/meta/doctypes/validate`              | Validate DocType metadata |
| POST   | `/api/v1/meta/doctypes/{name}/migration-plan` | Plan schema migration     |
| GET    | `/api/v1/documents/{doctype}/{name}`          | Get document              |
| POST   | `/api/v1/documents/{doctype}`                 | Create document           |
| PUT    | `/api/v1/documents/{doctype}/{name}`          | Update document           |
| DELETE | `/api/v1/documents/{doctype}/{name}`          | Delete document           |
| POST   | `/api/v1/methods/{method}`                    | Execute registered method |
| POST   | `/api/v1/documents/{doctype}/{name}/submit`   | Submit document           |
| POST   | `/api/v1/documents/{doctype}/{name}/cancel`   | Cancel document           |

Authenticated HTTP requests use a bearer token:

```http
Authorization: Bearer <session-token>
```

## Database

SQLite is the default database for standalone development.

The default configuration creates:

```text
./data/nodra-desk.db
./data/artifacts/
```

PostgreSQL can be configured for shared deployments.

Database configuration is managed through `config.yaml` and environment variables using the `NODRA_DESK_` prefix.

For example:

```sh
NODRA_DESK_CONFIG=config.yaml
NODRA_DESK_DATABASE_DSN=<database-dsn>
```

Never commit database credentials.

### Schema changes

Ent schemas are located in:

```text
ent/schema/
```

Generate Ent code after modifying schemas:

```sh
go run entgo.io/ent/cmd/ent generate ./ent/schema
```

Development auto migration is controlled by:

```yaml
database:
  auto_migrate: true
```

Production deployments should use reviewed, versioned Atlas migrations with automatic migration disabled.

See [migrations/README.md](migrations/README.md).

## Adding an application module

Application modules belong under:

```text
internal/modules/<module>
```

A module should contain its own domain logic, services, and application-facing DTOs.

Recommended responsibilities:

1. Keep business rules inside the module.
2. Keep database-specific operations behind repository boundaries.
3. Register application methods through the method registry.
4. Use the shared runtime for execution and permission validation.
5. Expose operations through the appropriate transport.

Transport adapters should remain thin. They translate incoming requests into runtime or application service calls and return the results.

Application-specific functionality must not be added to the universal platform unless it is genuinely a reusable framework capability.

## Verification

Run the project checks:

```sh
make test
make vet
make frontend-build
```

Build the desktop application:

```sh
make desktop-build
```

Build the HTTP server:

```sh
make server-build
```

For Linux desktop builds, install the GTK and WebKitGTK development packages required by the selected Wails release.

The HTTP server and frontend checks do not require desktop native libraries.


## Nodra CLI

Nodra includes a standalone command-line interface for generating DocType definitions, validating and publishing metadata, inspecting the database, and synchronizing physical DocType schemas.

### Build and run

Build the CLI binary:

```sh
make cli-build
```

The executable is created at `build/nodra`. Run it directly:

```sh
./build/nodra --help
```

You can also build and run a command through Make:

```sh
make cli CLI_ARGS="--help"
make cli CLI_ARGS="doctor"
make cli CLI_ARGS="doctype list"
```

Install the CLI into `GOBIN` (or `GOPATH/bin`):

```sh
make cli-install
```

### Command reference

| Command | Description |
| --- | --- |
| `nodra version` | Print CLI version, commit, and build date. |
| `nodra generate doctype <Name>` | Generate a starter DocType JSON definition. |
| `nodra doctype validate <path>` | Validate a DocType JSON definition without publishing it. |
| `nodra doctype publish <path>` | Validate and publish a DocType metadata revision. |
| `nodra doctype list` | List published DocTypes from the configured database. |
| `nodra db status` | Check database connectivity without running migrations. |
| `nodra db migrate` | Synchronize published DocType tables, columns, and indexes. |
| `nodra doctor` | Check configuration, database connectivity, and the published DocType catalog. |

Use `nodra --help` or `nodra <command> --help` for command-specific help.

### Generate a DocType

Generate a starter definition:

```sh
nodra generate doctype Customer
```

By default, this creates `doctypes/custom/Customer/doctype.json`.

Choose a module, add a description, or set an explicit output path:

```sh
nodra generate doctype Customer \
  --module CRM \
  --description "Customer records" \
  --output doctypes/crm/Customer/doctype.json
```

The generator refuses to overwrite an existing file.

### Validate and publish

Validate a definition without connecting to the database:

```sh
nodra doctype validate doctypes/crm/Customer/doctype.json
```

Publish it to the configured application database:

```sh
nodra doctype publish doctypes/crm/Customer/doctype.json
```

Publishing stores a metadata revision. It does not create or alter the physical DocType table. Run `nodra db migrate` afterward to synchronize the physical schema.

### List published DocTypes

List all published definitions:

```sh
nodra doctype list
```

Filter by module or output JSON:

```sh
nodra doctype list --module CRM
nodra doctype list --format json
nodra doctype list --module CRM --format json
```

### Database and diagnostics

Check database connectivity without running migrations:

```sh
nodra db status
```

Synchronize published DocType tables, columns, and indexes:

```sh
nodra db migrate
```

Run environment diagnostics:

```sh
nodra doctor
```

The migration command applies supported schema changes. Breaking or unsupported changes are reported for manual review rather than applied automatically.

### Configuration

Database-related commands accept `--config`. If omitted, the CLI uses `NODRA_DESK_CONFIG`; otherwise it uses the application's default configuration lookup.

Examples:

```sh
nodra doctor --config config.yaml
nodra db status --config config.yaml
nodra doctype list --config config.yaml
nodra doctype publish doctypes/crm/Customer/doctype.json --config config.yaml
nodra db migrate --config config.yaml
```

`doctype validate` only validates the local JSON file and does not require a database connection.
