# Nodra Desk Agent Instructions

These instructions apply to the entire repository. Follow the existing architecture and conventions before introducing anything new.

## Project principles

- Build Nodra Desk as a maintainable modular monolith.
- Keep the framework small, explicit, secure, and easy to understand. Prefer straightforward implementations over speculative abstractions or over-engineering.
- Preserve existing working behavior. Make focused changes and avoid unrelated refactoring, redesigns, or dependency changes.
- Read the relevant code and tests before changing a subsystem. Treat the current implementation as the source of truth when documentation and code differ; update documentation when an intentional behavior changes.
- Do not claim a task, test, build, migration, or verification succeeded unless it was actually performed and its result was observed.

## Architecture

- Backend flow: **Handler / Transport → Service → Repository → database/sql**.
- Use Go's standard `database/sql` package and the repository's existing SQLite/PostgreSQL drivers and dialect helpers.
- Do not add Ent, GORM, another ORM, or a second database abstraction.
- Business modules must use the existing module registration and lifecycle mechanisms in `internal/app`.
- Register application methods through the existing resource and method registries. Use the shared runtime and transport rather than creating module-specific HTTP servers or alternate API stacks.
- Keep desktop and HTTP access on the existing shared method/API contract. Do not add frontend-only desktop conditionals when a shared method can serve both transports.
- Keep dependencies flowing inward: transports call services; services use repositories and domain logic. Repositories own SQL persistence.
- Reuse existing authentication, Role.Permissions authorization, audit, metadata, schema, migration, and lifecycle facilities. Enforce authorization on the server for every protected operation; hiding a menu or button is not authorization.
- Do not change framework APIs or unrelated platform packages to make a module easier unless the change is necessary, minimal, and compatible with existing callers.

## Data and DocTypes

- Persist business records in **physical, module-owned database tables**.
- DocType metadata and the existing schema planner/executor are the supported way to define and migrate physical DocType tables where appropriate.
- Never introduce a generic document table, generic key/value business store, generic JSON business-record storage, or a runtime path that stores all business entities in one table.
- Do not introduce a generic storage resolver, generic storage abstraction, or field-ID layer.
- Keep framework/system tables distinct from application DocType tables, following existing naming and migration conventions.
- Schema changes must be safe for both SQLite and PostgreSQL. Use the existing dialect-aware placeholder, type, index, and migration helpers; do not hard-code one database's SQL behavior.
- Add appropriate primary keys, foreign keys, unique constraints, indexes, nullability, and checks. Validate references and business invariants in services as well as relying on database constraints.
- Use exact decimal-safe representations for monetary and quantity values. Do not use binary floating-point for financial calculations. Preserve precision and define rounding behavior explicitly.
- Use transactions for operations that must be atomic. A failed operation must roll back all of its related writes.
- Never silently delete or rewrite posted/committed business history. Use explicit cancellation, reversal, or correction workflows with auditability.

## Backend implementation

- Keep packages cohesive and names clear. Avoid unnecessary interfaces, factories, registries, wrappers, and generic frameworks.
- Put business rules in services/domain logic, not HTTP handlers or frontend components.
- Keep repositories focused on SQL and persistence mapping; do not hide business decisions in SQL helpers.
- Validate all untrusted input at the service boundary. Return useful, stable errors without exposing secrets, SQL details, or internal implementation data.
- Respect context cancellation and pass `context.Context` through I/O and database operations.
- Use parameterized SQL only. Never concatenate user input into SQL identifiers or values. Dynamic identifiers must come from trusted metadata and be safely quoted by existing schema/dialect utilities.
- Ensure retry-sensitive posting or mutation operations are idempotent where required.
- Keep audit records for sensitive and consequential actions using the existing audit service.

## Frontend implementation

- Preserve the existing React + TypeScript + TanStack Router, Query, and Form architecture and shadcn-based component system.
- Follow the current structure: `frontend/src/api/`, `components/`, `routes/`, `navigation.ts`, and `router.tsx`.
- Use the shared API client and registered backend methods. Do not use ad-hoc raw `fetch` calls or duplicate API clients.
- Use TanStack Query for server state and mutations, and TanStack Form for forms, following existing patterns.
- Use existing UI components, design tokens, spacing, typography, and compact workspace layout. Do not redesign screens or introduce a new visual system unless explicitly requested.
- Use Lucide icons through the project's existing icon conventions; avoid hand-written inline SVGs when an icon exists.
- All business screens must use real backend APIs. Do not ship demo data, fake success states, placeholder actions, or controls that do nothing.
- Include loading, empty, validation, error, and permission-denied states. Invalidate or update relevant queries after successful mutations.
- Menus and routes must follow existing navigation conventions and respect the user's available permissions.

## Security and permissions

- Follow least privilege and deny access by default.
- Enforce permissions in backend methods/services for view, create, update, submit/post, cancel, delete, and reports as applicable.
- Derive identity and grants from the authenticated runtime context. Never trust a role, user ID, permission list, or ownership claim supplied by the client.
- Validate ownership and linked-record access to prevent insecure direct object references.
- Protect against SQL injection, mass assignment, privilege escalation, cross-tenant or cross-company access where applicable, and accidental disclosure of secrets or personal data.
- Do not log passwords, tokens, credentials, or sensitive business data.
- Add tests for authorization failures as well as successful access.

## Testing and verification

- Add focused unit and integration tests for every meaningful behavior and regression.
- Test persistence and migrations against SQLite and PostgreSQL when the change touches database behavior. If a database or environment is unavailable, state that limitation explicitly.
- Test transaction rollback, validation, permissions, lifecycle transitions, duplicate/retry behavior, and boundary cases where relevant.
- Before reporting completion, run the applicable checks:
  - `gofmt` on changed Go files.
  - `go test ./...`
  - `go vet ./...`
  - Frontend type-check/lint scripts defined by the project.
  - Frontend production build.
- Inspect the final diff for unrelated changes, secrets, generated artifacts, and incomplete code.
- Report exactly which checks were run and whether they passed. Never describe an unrun check as passing.

## Git workflow

- Work only on the branch explicitly requested for the task. Do not commit to or merge into `main` unless explicitly authorized.
- Keep commits small and meaningful, with clear imperative messages.
- Do not force-push, rewrite shared history, or delete branches without explicit approval.
- Do not commit secrets, local environment files, build outputs, or unrelated formatting changes.
- At the end, summarize changed files, behavior delivered, migrations/API/UI changes, tests run, and any remaining limitations.

## Scope discipline

- Implement the requested functionality completely within the agreed scope, but do it in reviewable phases.
- Do not add features, dependencies, abstractions, or framework-wide changes merely because they might be useful later.
- If a requirement conflicts with these instructions or the established architecture, explain the conflict and choose the smallest safe solution rather than silently changing the architecture.
