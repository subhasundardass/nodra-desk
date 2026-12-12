# Nodra Desk — Phase 2 TODO

> Application-wide hardening and completion plan based on repository `main` at commit `101f831cdd4e8ec21fb656d91bf674a37faa77ea` (reviewed 2026-12-12). This is a planning document, not a claim that listed features are already implemented.
>
> **Priority:** P0 = security/data-loss blocker; P1 = production-readiness requirement; P2 = important improvement; P3 = future scale/optional enhancement.

## 0. Phase 2 objectives and release gates

- [ ] Complete the generic DocType document vertical slice through shared application services, HTTP, and Wails.
- [ ] Implement trustworthy identity, role resolution, and deny-by-default authorization.
- [ ] Make document mutations, lifecycle hooks, revisions, and audit records consistent and concurrency-safe.
- [ ] Make metadata publication and schema migrations authorized, reviewable, locked, and recoverable.
- [ ] Complete or explicitly defer artifact storage and background job execution.
- [ ] Establish secure production defaults, operational visibility, backup/restore, and deployment guidance.
- [ ] Add SQLite and PostgreSQL integration coverage, security tests, load tests, and measured performance baselines.
- [ ] Update documentation to distinguish implemented, partial, and planned capabilities.

**Release gate:** no open P0 items; P1 items completed or explicitly accepted as limitations; CI passes; SQLite/PostgreSQL migrations are tested; backup and restore have been demonstrated.

## 1. Authentication and identity

**Current finding:** HTTP authentication is an optional shared bearer token. User, Role, and Session schemas exist, but README says password/session flows are unfinished. A bearer token proves possession of a secret; it does not identify an individual user.

- [ ] **P0** Require authentication in production; allow no-auth mode only in explicit local development bound to loopback.
- [ ] **P0** Introduce an authenticated principal containing stable actor/user ID, credential/client ID, and server-resolved roles; store it in request context.
- [ ] **P0** Never accept actor, role, owner, or permission identity from request JSON/query parameters.
- [ ] **P1** Implement password authentication with Argon2id (or a maintained equivalent), normalized unique login identifiers, and constant-time verification.
- [ ] **P1** Implement sessions: cryptographically random tokens, hashed-at-rest token storage, expiry, rotation, logout/revocation, last-used tracking, and server-side invalidation.
- [ ] **P1** Implement API credentials separately from human sessions: hashed secrets, one-time secret display, role/scope assignment, expiry, revocation, and last-used metadata.
- [ ] **P1** Add login/API abuse controls: rate limits, safe failure messages, progressive delay/lockout policy, and security event logging.
- [ ] **P1** Revoke sessions when users are disabled, passwords change, or roles are removed.
- [ ] **P1** If browser auth uses cookies, set Secure, HttpOnly, SameSite and implement CSRF protection for state-changing requests.
- [ ] **P2** Add MFA for administrator accounts/sensitive operations.
- [ ] **P2** Add single-use, short-lived, hashed password-reset tokens and account recovery.
- [ ] **P2** Add session/device management and authentication event history without recording secrets.

**Acceptance tests:** invalid/expired/revoked credentials fail; changing a JSON role cannot escalate privileges; user disable/revocation takes effect without restart; no credential material appears in logs or database in plaintext.

## 2. Authorization and permission model

**Current finding:** DocType permissions are assembled into an in-memory service at startup. Runtime checks permissions, but changes may remain stale until restart. Role/permission schemas exist, but identity-to-role workflows are incomplete.

- [ ] **P0** Deny by default for missing principal, role, resource, method, or permission.
- [ ] **P0** Enforce authorization in shared services/platform operations, not only HTTP middleware or UI visibility.
- [ ] **P0** Resolve roles only from trusted server-side user/client assignments.
- [ ] **P1** Standardize actions: create, read, update/write, delete, submit, cancel, list, export, and method invocation.
- [ ] **P1** Define multiple-role semantics (union/explicit deny/precedence); remove ambiguous first-match behavior for duplicate rules.
- [ ] **P1** Make role and permission changes take effect immediately or within a documented bounded interval using safe versioned refresh.
- [ ] **P1** Add record-level rules for owner, team, company, branch, or other data boundaries where required.
- [ ] **P1** Add field-level read/write permissions for sensitive values.
- [ ] **P1** Protect metadata edits/publication, migrations, user/role administration, settings, exports, and artifact access with distinct permissions.
- [ ] **P1** Re-check authorization when queued/background actions execute.
- [ ] **P2** Add admin-facing permission diagnostics and comprehensive permission regression tests.

## 3. HTTP API security and correctness

**Current finding:** ServeMux routes provide health, jobs, and metadata read/validate/migration-preview operations. Bearer-token middleware is simple; some handlers limit JSON bodies to 1 MiB, but decoding, pagination, error mapping, and server timeouts need consistent treatment.

- [ ] **P0** Require auth for every non-public production route; make no-token behavior explicitly development-only.
- [ ] **P0** Add principal resolution and authorization middleware after authentication.
- [ ] **P0** Validate bind address/deployment mode; never expose an unauthenticated service on a public interface.
- [ ] **P1** Configure ReadHeaderTimeout, ReadTimeout, WriteTimeout, and IdleTimeout.
- [ ] **P1** Apply bounded request-body limits consistently to every JSON and upload endpoint.
- [ ] **P1** Reject malformed, empty, trailing, or multiple JSON values when one JSON object is expected; validate Content-Type.
- [ ] **P1** Validate path/query parameters and never pass unchecked filter, sort, projection, or pagination values into storage.
- [ ] **P1** Enforce default and maximum page sizes; reject negative/unreasonable offsets and limits.
- [ ] **P1** Standardize error envelopes and map validation/not-found/conflict/forbidden/unauthorized/internal errors to correct HTTP statuses.
- [ ] **P1** Add request IDs and structured logs; never log Authorization headers, tokens, passwords, bodies, or sensitive field values.
- [ ] **P1** Add per-IP/per-principal rate limits for login, expensive queries, exports, and uploads.
- [ ] **P1** Configure explicit CORS allow-lists when cross-origin browser access is required; no wildcard origin with credentials.
- [ ] **P1** Add TLS/reverse-proxy deployment guidance and graceful shutdown/in-flight request tests.
- [ ] **P2** Publish OpenAPI specification and stable API version/deprecation policy.
- [ ] **P2** Add ETag/If-Match or revision preconditions and idempotency keys for retry-sensitive operations.
- [ ] **P2** Consider compression only with decompressed-body limits and measured benefit.

## 4. Runtime and generic documents

**Current finding:** Runtime implements create/get/update/delete and submit/cancel, metadata validation, registries, permissions, and hooks. `internal/app/services.go` constructs Runtime but discards it; current HTTP transport does not receive Runtime. Generic list/query and method dispatch are not a complete exposed vertical slice.

- [ ] **P0** Wire Runtime through application services and expose intended operations through HTTP and Wails.
- [ ] **P0** Ensure both adapters call the same protected service operations and cannot bypass validation/authorization.
- [ ] **P1** Standardize method naming. Bootstrap currently registers qualified names such as `<DocType>.create`; tests/callers must use the same contract.
- [ ] **P1** Refresh metadata, resource, method, and permission registries atomically after successful publication.
- [ ] **P1** Implement generic list/query with bounded pagination and allow-listed filters, sort fields, and projections.
- [ ] **P1** Add optimistic concurrency using document revision; stale writes/transitions must return conflict.
- [ ] **P1** Set owner/created-by from authenticated principal, never client input.
- [ ] **P1** Protect framework fields (owner, status, revision, timestamps, identifiers) from arbitrary updates.
- [ ] **P1** Make naming-series allocation safe under concurrent creation; enforce uniqueness at database level.
- [ ] **P1** Define delete rules for submitted documents, child rows, and linked/referenced records.
- [ ] **P1** Ensure Link validation checks target existence and visibility; child-table persistence validates child type, parent, row identity, and permissions.
- [ ] **P1** Test defaults, required/read-only fields, numeric precision, type conversion, and unknown fields consistently on create/update.
- [ ] **P1** Define behavior for virtual, single, child, and submittable DocTypes.
- [ ] **P1** Enforce published workflow transitions rather than relying only on generic submitted/cancelled status.
- [ ] **P2** Add bounded bulk operations and schema-aware document import/export.

## 5. Transactions, hooks, and consistency

**Current finding:** document service/repository boundaries and lifecycle hooks exist. Transaction propagation across document writes, hooks, lifecycle state, revision, and audit requires a verified contract.

- [ ] **P0** Make each mutation atomic: validation, before-hooks, persistence, revision/status change, and audit write must succeed/fail together where they share the database.
- [ ] **P0** Prevent update/submit/cancel/delete races with transactions and optimistic locking or suitable row locks.
- [ ] **P1** Pass transaction-bound repositories/unit-of-work to hooks that must participate in the same transaction.
- [ ] **P1** Define deterministic hook order and failure semantics for create/update/delete/submit/cancel.
- [ ] **P1** Distinguish before-commit and after-commit hooks; never imply a committed write was rolled back because an after-hook failed.
- [ ] **P1** Keep external network calls outside database transactions.
- [ ] **P1** Add transactional outbox, retries, and idempotent delivery for reliable post-commit side effects.
- [ ] **P1** Add hook timeouts, cancellation, panic policy, and structured error handling.
- [ ] **P1** Ensure metadata cannot execute arbitrary Go, JavaScript, shell, or SQL; executable behavior remains reviewed Go registrations.

## 6. Metadata catalog and publication

**Current finding:** metadata definitions, validation, published lookup, checksums, and immutable registry snapshots exist. Phase 1 documentation says edited definitions are not published and runtime DocType creation/publication is not yet supported by those endpoints.

- [ ] **P0** Separate draft, validated, approved, and published states; validation/preview must never publish.
- [ ] **P0** Require authorization for metadata creation, edit, publication, and rollback.
- [ ] **P1** Persist immutable revisions with actor, timestamp, checksum, source revision, and state.
- [ ] **P1** Add draft editing/history without mutating the active published definition.
- [ ] **P1** Validate Link/child targets, dependency cycles, workflow, permissions, naming, field IDs, defaults, and indexes before publication.
- [ ] **P1** Atomically publish metadata and refresh matching resource/method/permission registries as one version.
- [ ] **P1** Use revision/checksum preconditions to prevent lost updates from concurrent metadata editors.
- [ ] **P1** Define rollback to prior revisions and database compatibility rules.
- [ ] **P1** Add validated import/export and startup compatibility checks.
- [ ] **P2** Add metadata diff/history UI and readable migration impact report.

## 7. Schema migration and database safety

**Current finding:** dialect mapping, introspection, planning, execution, migration persistence, and approval checks exist. The service verifies the submitted preview against the saved plan, but approval identity, concurrent execution, crash recovery, and dialect-specific guarantees need production validation. Framework/Ent migrations and runtime DocType migrations are separate concerns.

- [ ] **P0** Do not let a client-supplied boolean alone authorize destructive DDL; bind approval to authenticated actor, migration ID, and persisted checksum.
- [ ] **P0** Re-check authorization and source schema/revision immediately before execution.
- [ ] **P0** Prevent concurrent migrations for the same DocType/table across processes with a database-backed lock.
- [ ] **P0** Make retries idempotent and recover safely from partial execution or process crash.
- [ ] **P1** Track preview/approved/running/executed/failed/needs-recovery states, per-step progress, timestamps, and safe errors.
- [ ] **P1** Add startup reconciliation for crashes between DDL and status persistence.
- [ ] **P1** Verify identifier quoting and SQLite/PostgreSQL type mapping; never interpolate untrusted metadata into SQL.
- [ ] **P1** Test add/rename/type-change/drop/index/unique/foreign-key operations against populated databases on both engines.
- [ ] **P1** Require default/backfill for new required fields and explicit transformations for type changes.
- [ ] **P1** Require explicit destructive-change acknowledgement and verified backup; prefer staged deprecation to immediate deletion.
- [ ] **P1** Verify SQLite rebuild/copy/swap, foreign keys, and indexes; verify PostgreSQL DDL transactions and locks.
- [ ] **P1** Keep framework migrations separate from runtime DocType migrations; production Ent auto-migration stays disabled.
- [ ] **P1** Test clean install, upgrade, interrupted upgrade, retry, recovery, and restore.
- [ ] **P2** Add generated SQL review, risk/downtime estimates, dry-run output, and migration metrics.

## 8. Database and repository layer

**Current finding:** Ent repositories and SQLite/PostgreSQL drivers exist. SQLite defaults to one connection with foreign keys and busy timeout. Database wrapper owns Ent and SQL handles; pool, integrity, and shutdown behavior need verification.

- [ ] **P0** Verify parameterized queries everywhere; restrict dynamic SQL to the reviewed schema-management boundary.
- [ ] **P0** Verify foreign keys, unique constraints, and required indexes for all framework relationships/identifiers.
- [ ] **P1** Add repository transactions for multi-entity operations.
- [ ] **P1** Review indexes against actual query plans: jobs, metadata revisions, documents by DocType/name/owner/status, sessions, audit, migrations.
- [ ] **P1** Configure PostgreSQL pool lifetime/idle lifetime and validate pool sizing.
- [ ] **P1** Document/test SQLite single-writer behavior and busy/locked handling.
- [ ] **P1** Add bounded query contexts/timeouts and separate liveness from database readiness.
- [ ] **P1** Verify all owned DB resources close correctly and shutdown is safe.
- [ ] **P1** Implement and exercise SQLite/PostgreSQL backup and restore; protect database/data directories with restrictive permissions.
- [ ] **P2** Add slow-query diagnostics, pool stats, query-plan review, and retention/archival policies for jobs/sessions/audit/migrations.

## 9. Audit trail and observability

**Current finding:** audit entry/repository/service abstractions and tests exist, but audit is not wired in application bootstrap and the reviewed tree does not show a concrete persistent audit adapter.

- [ ] **P0** Persist security-sensitive events: login/logout/failure, credential and role changes, metadata publication, migration approval/execution, document mutation/lifecycle, export, and artifact access.
- [ ] **P0** Record actor, credential/client, action, resource, record ID, timestamp, outcome, request ID, and revision.
- [ ] **P0** Never record passwords, bearer/session tokens, or unrestricted sensitive values.
- [ ] **P1** Implement persistent audit repository and wire it through application services.
- [ ] **P1** Write audit events in the same transaction as protected changes where possible; restrict audit update/delete access.
- [ ] **P1** Add structured logs and metrics for HTTP, DB, jobs, migrations, hooks, and Runtime operations.
- [ ] **P1** Add request correlation IDs and safe health/readiness diagnostics.
- [ ] **P2** Add OpenTelemetry tracing, log retention/export guidance, and tamper-evidence/external audit export where required.

## 10. Jobs and background processing

**Current finding:** jobs service, Ent persistence, HTTP list/create/get/cancel endpoints, and tests exist. README identifies background execution as unfinished; persisted job records are not yet a complete worker queue.

- [ ] **P1** Define and enforce legal job states: queued, running, succeeded, failed, cancelled.
- [ ] **P1** Implement worker/dispatcher with bounded concurrency, graceful shutdown, leases/heartbeats, and crash recovery.
- [ ] **P1** Implement cooperative cancellation, retry/backoff/max attempts, and dead-letter/failed state.
- [ ] **P1** Require registered handler names; never execute arbitrary client-provided code/task names.
- [ ] **P1** Make handlers idempotent or deduplicate retries; authorize job creation/list/read/cancel and enforce ownership.
- [ ] **P1** Bound input/result sizes and redact secrets in stored payloads/logs.
- [ ] **P2** Add progress reporting, duration metrics, safe result retrieval, queue metrics, and load tests.

## 11. Artifact and file storage

**Current finding:** Artifact schema and local storage configuration exist; README says file operations are not implemented. Configuration currently supports local storage only.

- [ ] **P1** Define artifact service/repository for upload, download, metadata, delete, and listing.
- [ ] **P1** Enforce upload size/type limits and inspect actual content; do not trust filename or MIME type.
- [ ] **P1** Generate server-side storage keys; prevent path traversal, arbitrary filesystem access, and overwrite attacks.
- [ ] **P1** Store files outside executable/static roots with restrictive permissions.
- [ ] **P1** Enforce per-artifact authorization including download; record checksum, size, owner, and timestamps.
- [ ] **P1** Define scanning/quarantine policy for untrusted uploads and recovery when DB metadata/file writes disagree.
- [ ] **P1** Add safe orphan cleanup and retention policy.
- [ ] **P2** Add an optional S3-compatible driver behind the same storage interface; use short-lived signed URLs only if needed.

## 12. Frontend and Wails desktop

**Current finding:** frontend is a small React/TypeScript job queue; API access is centralized in `frontend/src/api.ts`; Wails bindings are generated. Desktop dev Make target sets `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` for a constrained development environment.

- [ ] **P0** Ensure desktop bridge methods enforce identical service-level authorization/validation as HTTP.
- [ ] **P0** Do not expose privileged Go methods, raw DB access, or arbitrary filesystem access directly to frontend.
- [ ] **P1** Review Wails v3 origins, navigation policy, external URL handling, asset serving, and bridge exposure.
- [ ] **P1** Keep WebKit sandbox bypass strictly in the documented local development path; never production.
- [ ] **P1** Protect frontend credentials; avoid long-lived bearer secrets in localStorage. Prefer secure platform storage or short-lived sessions.
- [ ] **P1** Add CSP/security headers for web frontend and review XSS/unsafe HTML/dependency risks.
- [ ] **P1** Handle expired sessions, forbidden actions, network errors, and API timeouts consistently.
- [ ] **P1** Keep API contracts generated/type-checked from one source; add frontend typecheck/lint/test CI.
- [ ] **P2** Add accessible loading/error/empty states, keyboard navigation, component/E2E tests, desktop smoke tests, and bundle-size review.

## 13. Configuration, secrets, and deployment

**Current finding:** Viper supports YAML and `NODRA_DESK_*` environment overrides. Root currently contains both `config.yaml` and `config.example.yaml` with identical content; the HTTP token is read separately from `NODRA_DESK_HTTP_TOKEN`.

- [ ] **P0** Verify `config.yaml`, DB dumps, artifact data, tokens, and private keys are never committed; inspect Git history for accidental secrets. Ignore local config and commit sanitized examples only.
- [ ] **P0** Require strong production secrets from environment/secret manager; no sample/default credentials.
- [ ] **P0** Validate production configuration strictly: public bind requires auth, production auto-migration is disabled, storage paths are safe, and required secrets exist.
- [ ] **P1** Add explicit environment mode with secure production defaults and development-only overrides.
- [ ] **P1** Validate HTTP address, storage/data paths, DSN, and pool settings; redact secrets from diagnostics.
- [ ] **P1** Document secret rotation, credential revocation, TLS/reverse proxy, firewall, service account, file permissions, backups, and upgrades.
- [ ] **P1** Add CI for tests, vet/static analysis, formatting, frontend build, secret scanning, and dependency vulnerability scanning.
- [ ] **P2** Add reproducible release builds, version metadata, SBOM, signed artifacts, and deployment examples after runtime contracts stabilize.

## 14. Performance and scalability

**Rule:** measure first; optimize proven bottlenecks without weakening correctness or security.

- [ ] **P1** Establish benchmarks for metadata load/lookup, document validation/create/get/update, permissions, jobs listing, schema introspection, and migration planning.
- [ ] **P1** Add load tests for concurrent HTTP reads/writes, authentication, document lifecycle, and job processing.
- [ ] **P1** Enforce bounded pagination and avoid unbounded collection reads.
- [ ] **P1** Profile N+1 reads in Link validation, child-table validation, document lists, and metadata dependency checks.
- [ ] **P1** Add indexes based on measured query plans on SQLite and PostgreSQL.
- [ ] **P1** Bound worker concurrency, queue capacity, request sizes, timeouts, and memory-intensive operations.
- [ ] **P2** Profile CPU, heap, allocations, goroutines, lock contention, and DB wait under representative workloads.
- [ ] **P2** Consider compiled metadata/permission caches only with versioned invalidation and correctness tests.
- [ ] **P2** Consider prepared statements, JSON conversion reductions, compression, and response caching only where benchmarks show benefit.
- [ ] **P3** Consider read replicas, partitioning, and horizontal scaling only when measured workload requires them.

## 15. Testing and quality engineering

**Current finding:** unit tests exist for jobs, audit, metadata, migrations, schema, registries, permissions, hooks, documents, and Runtime. README notes PostgreSQL integration coverage is not yet established.

- [ ] **P0** Add tests for auth bypass, privilege escalation, role spoofing, IDOR, unauthorized metadata publication, and migration approval.
- [ ] **P0** Add concurrency/transaction tests for duplicate creation, simultaneous updates, submit/cancel races, and migration locks.
- [ ] **P1** Add end-to-end integration tests from HTTP/Wails through services and repositories to DB.
- [ ] **P1** Run integration suites against SQLite and PostgreSQL.
- [ ] **P1** Test clean install, supported upgrades, interrupted migration, retry, recovery, backup, and restore.
- [ ] **P1** Add fuzz tests for metadata JSON, field values, query parsing, and migration-plan inputs.
- [ ] **P1** Add Go race detector and static analysis to CI.
- [ ] **P1** Add frontend typecheck, lint, unit tests, and build to CI.
- [ ] **P1** Report coverage and focus on security/transaction/migration branches rather than a vanity percentage.
- [ ] **P2** Add browser E2E and desktop smoke tests on supported platforms; retain reproducible benchmark reports.

## 16. Documentation and developer experience

- [ ] **P1** Reconcile README architecture diagram with actual package boundaries and shared application services.
- [ ] **P1** Update current-scope section to separate implemented, partial, and planned functionality.
- [ ] **P1** Document authentication/principal/role resolution, permission evaluation, API errors/pagination, document lifecycle, hook transaction semantics, and migration recovery.
- [ ] **P1** Document SQLite/PostgreSQL differences, production configuration, backup/restore, upgrade, artifact storage, and known downgrade limitations.
- [ ] **P2** Fill the currently empty `docs/architecture` pages and add architecture decision records for auth, dynamic schema, permission semantics, transactions, and migration guarantees.
- [ ] **P2** Add contributor guide and local development troubleshooting.

## 17. Recommended implementation order

1. [ ] **Security foundation:** production config validation, principal model, credential/session design, deny-by-default authorization.
2. [ ] **Runtime vertical slice:** application wiring, HTTP/Wails document APIs, canonical method names, CRUD/lifecycle tests.
3. [ ] **Data integrity:** transactions, optimistic concurrency, naming/uniqueness, Link/child persistence, audit integration.
4. [ ] **Metadata/migrations:** publication lifecycle, atomic registry refresh, authenticated approval, locks, crash recovery.
5. [ ] **Operations:** HTTP limits/timeouts/rate limits, structured logs, metrics, health/readiness, backup/restore.
6. [ ] **Jobs and artifacts:** worker lifecycle and secure file operations, if in Phase 2 product scope.
7. [ ] **Performance:** establish baselines, profile, optimize measured bottlenecks, load test.
8. [ ] **Release quality:** CI security gates, SQLite/PostgreSQL integration, docs, packaging, deployment checks.

## 18. Repository-specific findings to verify first

These are source-review observations, not assumptions that every feature is absent from all possible runtime configurations.

- [ ] **P0** `internal/app/services.go` constructs Runtime but discards it; HTTP transport currently accepts jobs and metadata only.
- [ ] **P0** The bearer token is a shared secret, not an authenticated user. Do not permanently equate it with Administrator or accept role from request input.
- [ ] **P1** Permission records are assembled from published metadata at startup; implement safe refresh/version behavior.
- [ ] **P1** Bootstrap registers qualified method names (`<DocType>.<operation>`); keep Runtime callers and tests consistent.
- [ ] **P1** Audit service is not wired in bootstrap; reviewed tree does not show a concrete persistent audit adapter.
- [ ] **P1** User/Role/Session schemas exist, but README says password/session flows and role authorization are unfinished.
- [ ] **P1** Artifact schema/config exist, but README says artifact file operations are unfinished.
- [ ] **P1** Jobs endpoints manage persisted records, but README says background execution is unfinished.
- [ ] **P1** Metadata API offers published reads, validation, and migration preview; it does not publish edits or execute runtime DocType DDL through those endpoints.
- [ ] **P1** README recommends production Ent auto-migration disabled and reviewed Atlas migrations; verify startup enforces this in production.
- [ ] **P1** Root `config.yaml` is tracked and currently matches the example; verify it has no secrets or machine-specific values and ignore local config.
- [ ] **P1** Desktop development target sets a WebKit sandbox bypass environment variable; isolate it to local development.
- [ ] **P2** Frontend currently contains a small job-queue UI; metadata editor, forms, lists, and document workflows remain future work.
- [ ] **P2** `docs/architecture` contains empty framework/metadata/storage pages; fill them as decisions are finalized.

## 19. Phase 2 definition of done

- [ ] No production endpoint works without a valid authenticated principal.
- [ ] No client can assign itself a role, owner, or privileged identity.
- [ ] Every document and metadata operation is authorized in shared services.
- [ ] Permission changes and credential revocations take effect as documented.
- [ ] Document mutations/lifecycle transitions are transactionally consistent and concurrency-safe.
- [ ] Audit records identify actor and outcome without storing secrets.
- [ ] Metadata publication and migrations are authorized, locked, recoverable, and tested.
- [ ] SQLite and PostgreSQL integration suites pass.
- [ ] HTTP and Wails adapters enforce equivalent security behavior.
- [ ] Backup and restore have been exercised successfully.
- [ ] Benchmarks/load tests establish known performance limits.
- [ ] CI runs formatting, tests, vet/static analysis, frontend checks, race/security checks, and dependency scanning.
- [ ] Documentation reflects shipped behavior and remaining limitations.
