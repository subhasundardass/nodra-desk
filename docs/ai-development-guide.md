# AI development guide

This guide defines the repository context and working rules for AI coding agents. It describes the current implementation and the constraints that should be preserved during routine development.

## 1. Establish the correct repository state

- Confirm the requested repository and target branch before inspecting or editing files.
- The documentation baseline for this guide is the `home` branch. The GitHub default branch may be different; do not assume it contains the latest implementation.
- Read the relevant source files and tests on the target branch before proposing a change. Do not rely on an old conversation summary when current source can verify the behavior.
- Check `git status` and the existing diff before editing. Never overwrite unrelated user changes.
- Keep changes focused. Do not perform unrelated refactors, dependency upgrades or formatting sweeps.

## 2. Architecture boundaries

Nodra Desk is a modular monolith with one shared runtime.

| Area | Owns |
| --- | --- |
| `cmd/` | Desktop, HTTP server and CLI entry points |
| `internal/app/` | Composition root, dependency wiring and module lifecycle |
| `internal/transport/` | HTTP and Wails adapters; request/response translation |
| `internal/infrastructure/database/` | Database connection, SQL handle, framework schema migration and dialect |
| `internal/modules/` | Application-specific business behavior |
| `platform/` | Reusable framework capabilities |
| `frontend/` | React/TypeScript application and generated desktop bindings |
| `migrations/` | Reviewed SQL migration documentation |

Dependency direction should keep business rules out of transport adapters. Both transports must use the same runtime and permission enforcement. Do not add application-specific business policy to a platform package unless it is genuinely reusable.

### Runtime and modules

The shared runtime coordinates published metadata, document operations, resource and method registries, Role.Permissions checks, hooks and the background job engine.

Application modules implement the module contract in `internal/app/module.go`. Registration happens before optional initialization. Modules should register resources, methods and hooks; they should not create duplicate platform services. The current ModuleContext exposes Metadata, Documents, Resources, Methods and Hooks. Do not assume it exposes the job engine.

The Jobs demo module and the platform background job engine are separate: `internal/modules/jobs` is application functionality; `platform/job` is framework infrastructure.

## 3. DocType and persistence rules

- DocType metadata is the source of truth for DocType structure, fields, workflow hints and schema planning. Role.Permissions is the only source of access grants.
- Normalize and validate metadata before publication or schema planning.
- Metadata publication and physical schema synchronization are separate steps.
- Use the CLI workflow: generate/validate/publish the DocType, then run `nodra db migrate` when the physical schema must change.
- Physical application DocType tables use `tbl_<doctype>`.
- Framework/system tables do not use the `tbl_` prefix.
- Scalar DocTypes and Single DocTypes use physical DocType tables.
- A DocType with a `Table` field currently falls back to generic compatibility persistence. Physical child-row ownership, ordering and persistence are not complete. Do not claim otherwise or silently change this fallback.
- Single DocTypes have one fixed record whose name is the DocType name; they are not ordinary list resources.
- Preserve framework-managed columns and optimistic revision behavior. Inspect the schema mapper and storage implementation before changing a column or type.

Do not reintroduce a generic-document-only architecture for ordinary DocTypes. Equally, do not remove the child-table compatibility path until physical parent/child persistence is implemented and tested.

## 4. Database and SQL safety

SQLite supports standalone/local use; PostgreSQL supports shared deployments. Keep dialect-specific behavior explicit and test both engines for schema and query changes where practical.

Two schema workflows must not be conflated:

1. SQL framework/system schema management.
2. `nodra db migrate` for published DocType physical tables, columns and indexes.

Production schema changes must be reviewed and applied as a separate deployment step. Do not enable development auto-migration in production.

For SQL:
- Bind every data value as a parameter.
- Derive identifiers from validated metadata and quote them in the schema/storage layer.
- Never concatenate client-supplied field names, sort expressions, table names or SQL fragments.
- The query builder protects SQL syntax; it does not enforce authorization or field-level allow-lists.
- Apply runtime permissions and metadata validation before executing queries.
- Avoid raw SQL where the existing repository, query builder or ORM provides the required operation. If raw SQL is necessary, keep it parameterized, dialect-aware and covered by tests.

## 5. Authentication and authorization

- Authentication is database-backed and uses server-side session records.
- Session tokens are generated for clients; only token hashes are stored.
- Current session behavior includes idle expiry and an absolute lifetime. Inspect `platform/auth/session.go` and tests before changing policy values.
- Logout and explicit session revocation must invalidate the corresponding persisted session.
- Password changes revoke the user's sessions.
- Authorization uses the authenticated user's roles loaded by the server. Never trust roles supplied by the frontend.
- Role.Permissions must be checked by the runtime. DocType metadata does not define access grants. Hiding a UI action is not security.
- When changing authentication, sessions, permissions, or middleware, add tests for both permitted and denied cases and for expired/revoked sessions.

## 6. Frontend and UI rules

Read `docs/ui-design-system.md` before making any UI change.

- Reuse shared components from `frontend/src/components/ui/`.
- Use existing `erp-*` classes and `--nd-*` design tokens.
- Do not invent duplicate button, input, badge, table or form styling.
- Do not change `style.css`, `design-system.css`, shared components, app-shell geometry or global tokens to solve a module-local issue unless the task explicitly requests a global design-system change.
- Scope module CSS beneath a unique module root class.
- Avoid broad element selectors, ID selectors, `!important`, and unnecessary inline styles.
- Preserve keyboard accessibility, visible focus, labels, validation and responsive behavior.
- Do not claim a UI fix is verified without running the relevant checks and, when available, inspecting the rendered UI.

## 7. Change workflow

Before implementation:

1. Identify the exact behavior requested and the owning package.
2. Read the relevant source, tests and maintained architecture guide.
3. Trace callers and dependencies; identify desktop and HTTP paths if the change crosses the runtime boundary.
4. State any current limitation or compatibility behavior that must remain intact.

During implementation:

1. Make the smallest coherent change in the owning layer.
2. Preserve public contracts unless the task explicitly asks to change them.
3. Add or update tests alongside behavior changes.
4. Update maintained documentation when a public contract, package boundary, security guarantee or operational procedure changes.
5. Do not edit generated files by hand; use the repository's generation commands.

Before reporting completion, run relevant checks and report exact results. Typical checks:

```sh
go test ./...
go vet ./...
cd frontend && pnpm build
```

Use the repository Make targets when they provide the same check. A desktop build may require platform-native Wails dependencies; distinguish an environment limitation from a code failure.

## 8. Documentation rules

- Current architecture documents describe code that exists today.
- Label historical design plans and future proposals clearly.
- When source and documentation disagree, verify source and tests, then correct the maintained documentation.
- Do not copy old README/API descriptions as proof that a route or feature still exists.
- Do not expose secrets, real customer data, production DSNs, tokens, or private configuration in docs, examples, prompts or commits.

## 9. Useful references

- [Framework architecture](architecture/framework.md)
- [Metadata and DocTypes](architecture/metadata.md)
- [Storage architecture](architecture/storage.md)
- [Application modules](application-modules.md)
- [UI design system](ui-design-system.md)
- [Physical document storage](../platform/documents/PHYSICAL_STORAGE.md)
- [Query builder](../platform/query/README.md)
- [Database migration workflow](../migrations/README.md)
- [Database backup and recovery](operations/database-backups.md)


## 10. Error reporting and diagnostics

- Keep errors understandable to new application users and useful to developers.
- Preserve original causes with Go error wrapping (`%w`) and retain `errors.Is` / `errors.As` behavior.
- Capture source frames at the layer where an unexpected error originates. Capturing only in an HTTP handler identifies the transport layer, not the failing operation.
- HTTP and desktop adapters expose source paths and stack traces only when `app.environment: development`.
- Production responses must not expose source paths, SQL messages, or stack traces. Full diagnostics remain in server logs.
- Unexpected HTTP errors use a stable error code and a human-readable summary. The optional development-only `details` object contains the cause, source file, line, and stack frames.
- Add tests for both development diagnostics and production redaction when introducing a new error path.
