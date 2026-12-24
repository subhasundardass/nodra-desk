# Nodra Desk — Project TODO

> Status review of `home` at `51937e6630e975cb80bd683ca28ef0b418fa6b78` (2026-12-20).
>
> This document tracks the current implementation, verified gaps, and release work. A checked item means the capability is present in the reviewed source; it does **not** mean production readiness or complete test coverage has been demonstrated.
>
> **Priority:** P0 = security/data-integrity blocker; P1 = production-readiness requirement; P2 = important improvement; P3 = optional/future scale.

## Status key

- [x] Implemented in the reviewed source.
- [ ] Not implemented, incomplete, or still requiring verification.
- Do not mark an item complete based only on a typecheck, UI, schema, or abstraction existing. Verify the end-to-end behavior and tests.

## 1. Completed foundation

The following work is present in the current `home` source:

- [x] Go application with Wails desktop and standalone HTTP transports.
- [x] Shared Runtime is constructed through application services and passed to the HTTP transport.
- [x] Runtime exposes document operations, resource/method registries, metadata, permissions, hooks, and the background job engine.
- [x] Application module registration and initialization lifecycle, including reverse-order shutdown of initialized modules and rollback on initialization failure.
- [x] HTTP transport receives platform services rather than importing application module implementations directly; Jobs is adapted through the application layer.
- [x] Password hashing and verification using Argon2id.
- [x] Database-backed user sessions with random tokens, hashed token persistence, expiry, authentication, logout, and password-change session revocation.
- [x] Authenticated user roles are loaded from the database/session; desktop does not rely on frontend-supplied role values.
- [x] Runtime document operations include create, get, update, delete, submit, and cancel paths with metadata validation and permission checks.
- [x] Physical DocType storage operations exist alongside legacy generic-storage methods. **Physical-only storage is not yet considered complete; see section 3.**
- [x] Frontend API is split into focused client, metadata, documents, links, and jobs modules, with a compatibility entry point.
- [x] Reusable metadata-driven DocumentWorkspace and DocType-specific resource browser.
- [x] Document list includes metadata-aware filtering and field-type formatting.
- [x] Frontend handles Single DocType workspace flow in the implementation; verify desktop and HTTP behavior before treating all edge cases as closed.
- [x] Frontend route tabs can distinguish DocType-specific workspaces.
- [x] Frontend typecheck and production build were reported passing after the latest frontend changes. Backend tests, CI, and PostgreSQL integration are not asserted by this entry.

## 2. Immediate P0 — security and data integrity

### Authentication and identity

- [ ] Require an authenticated principal for every non-public production operation. No-auth mode must be explicitly development-only and loopback-bound.
- [ ] Use one trusted principal model across HTTP, Wails, Runtime, methods, jobs, and document services, carrying stable actor ID, credential/client identity, and server-resolved roles.
- [ ] Ensure actor, role, owner, created-by, and permission identity cannot be supplied or overridden by request payloads.
- [ ] Verify production configuration rejects public unauthenticated binds and weak/default secrets.
- [ ] Add login/API abuse protection: rate limits, progressive delay or lockout policy, and security event logging.
- [ ] Verify session revocation on user disable, role removal, password change, and administrative revocation. Password-change revocation is implemented; the other cases still need end-to-end verification.
- [ ] Add separate API credentials for third-party integrations: hashed secrets, one-time display, scopes/roles, expiry, revocation, and last-used tracking.
- [ ] If browser authentication uses cookies, configure Secure, HttpOnly, SameSite, and CSRF protections.

### Authorization

- [ ] Deny by default for missing principal, role, resource, method, or permission.
- [ ] Enforce authorization in shared Runtime/service operations, not only in HTTP middleware or frontend visibility.
- [ ] Define deterministic multiple-role semantics (union, explicit deny, or precedence); remove first-match ambiguity.
- [ ] Apply permissions consistently to list, export, method invocation, metadata administration, migration, user/role administration, jobs, and artifacts.
- [ ] Prevent record-level IDOR and unauthorized access to linked documents.
- [ ] Add record-level rules (owner/team/company/branch as required) and field-level read/write permissions.
- [ ] Re-check authorization when queued/background work executes.

### Document integrity

- [ ] Ensure all ordinary DocTypes use physical `tbl_<doctype>` storage as the supported persistence model.
- [ ] Audit and remove generic document-table persistence and unused generic list/create/read/update/delete paths if they remain reachable. Do not remove generic metadata/system tables without checking their purpose.
- [ ] Protect framework-managed fields (name, owner, creation/update timestamps, status, revision) from arbitrary client updates.
- [ ] Add optimistic concurrency/revision checks so stale updates and lifecycle transitions return conflict.
- [ ] Make naming-series allocation concurrency-safe and enforce uniqueness in the database.
- [ ] Validate Link target existence and visibility.
- [ ] Define and test child-table persistence, parent/child identity, ownership, permissions, and transaction behavior.
- [ ] Define delete rules for submitted documents and linked/referenced records.
- [ ] Verify Single, Child, Virtual, and Submittable DocType behavior across create/read/update/list/delete and lifecycle operations.
- [ ] Enforce workflow transitions from published workflow definitions rather than relying only on generic document status.

### Transactions and audit

- [ ] Make document mutation atomic across validation, before-hooks, persistence, revision/status changes, and audit writes where they share the database.
- [ ] Prevent concurrent update/submit/cancel/delete races with transactions and optimistic locking or suitable row locks.
- [ ] Pass transaction-bound repositories/unit-of-work to hooks that must participate in the mutation.
- [ ] Define deterministic hook order, before-commit/after-commit semantics, timeouts, cancellation, and failure behavior.
- [ ] Implement a persistent audit repository and wire it into application bootstrap.
- [ ] Persist security-sensitive events: login/logout/failure, credential and role changes, metadata publication, migration approval/execution, document mutation/lifecycle, export, and artifact access.
- [ ] Record actor, credential/client, action, resource, record ID, timestamp, outcome, request ID, and revision; never store passwords, tokens, or unrestricted sensitive values.

## 3. Physical DocType storage and document API

- [ ] Trace every document CRUD/list/link lookup call from HTTP and Wails through Runtime to repository/ORM.
- [ ] Confirm no ordinary document operation silently falls back to generic document-table storage.
- [ ] Remove obsolete generic storage code only after all callers and tests are migrated to physical tables.
- [ ] Keep system tables (for example `name_series` and migration/metadata tables) distinct from `tbl_<doctype>` application tables.
- [ ] Verify physical table naming, identifier quoting, field-to-column mapping, type conversion, defaults, required/read-only validation, and index creation.
- [ ] Verify list filters, sorting, projections, pagination, and Link search use allow-listed metadata fields and bounded limits.
- [ ] Ensure HTTP and Wails expose the same intended CRUD and lifecycle operations through Runtime.
- [ ] Add end-to-end API examples and tests for third-party application resources/methods, including authorization and validation.
- [ ] Define stable API error envelopes and correct unauthorized/forbidden/not-found/validation/conflict/internal status mapping.

## 4. Runtime, methods, and permissions

- [ ] Verify Runtime method dispatch and qualified method naming (`<DocType>.<operation>`) consistently across bootstrap, HTTP, Wails, modules, and tests.
- [ ] Refresh metadata, resource, method, and permission registries atomically after successful metadata publication.
- [ ] Ensure a failed refresh leaves the previous published registry usable.
- [ ] Ensure permission changes take effect immediately or within a documented bounded interval without restarting the application.
- [ ] Protect method registration/invocation and prevent untrusted metadata from executing arbitrary Go, JavaScript, shell, or SQL.
- [ ] Add regression tests for missing methods, unauthorized methods, stale metadata, and concurrent registry refresh.

## 5. Metadata catalog and publication

- [ ] Implement clear draft, validated, approved, and published states; validation/preview must never publish.
- [ ] Require authorization for metadata create/edit/publish/rollback.
- [ ] Persist immutable metadata revisions with actor, timestamp, checksum, source revision, and state.
- [ ] Prevent concurrent metadata edits from overwriting newer revisions.
- [ ] Validate Link/child targets, dependency cycles, workflow, permissions, naming, defaults, and indexes before publication.
- [ ] Publish metadata and refresh resource/method/permission registries as one atomic version.
- [ ] Define rollback to prior revisions and database compatibility rules.
- [ ] Add metadata diff/history and readable migration impact UI.

## 6. Schema migration and database safety

- [ ] Bind destructive migration approval to authenticated actor, migration ID, and persisted plan checksum; a client boolean must not authorize DDL.
- [ ] Re-check authorization and source schema/revision immediately before execution.
- [ ] Prevent concurrent migrations for the same DocType/table across processes with a database-backed lock.
- [ ] Make retries idempotent and recover safely after partial execution or process crash.
- [ ] Track preview/approved/running/executed/failed/needs-recovery states and per-step progress.
- [ ] Add startup reconciliation for crashes between DDL and status persistence.
- [ ] Verify identifier quoting and SQLite/PostgreSQL type mapping; never interpolate untrusted metadata into SQL.
- [ ] Test add/rename/type-change/drop/index/unique/foreign-key operations against populated SQLite and PostgreSQL databases.
- [ ] Require defaults/backfills for new required fields and explicit transformations for type changes.
- [ ] Require explicit destructive-change acknowledgement and verified backup.
- [ ] Keep framework migrations separate from runtime DocType migrations; production Ent auto-migration stays disabled.
- [ ] Test clean install, upgrade, interrupted upgrade, retry, recovery, and restore.

## 7. HTTP API and desktop security

- [ ] Require authentication on every non-public production route and resolve the principal before Runtime execution.
- [ ] Configure HTTP ReadHeaderTimeout, ReadTimeout, WriteTimeout, and IdleTimeout.
- [ ] Apply bounded request-body limits consistently; reject malformed, empty, trailing, or multiple JSON values where one object is expected.
- [ ] Validate Content-Type, path/query parameters, filters, sort fields, projections, offsets, and limits.
- [ ] Add request IDs and structured logs; never log authorization headers, tokens, passwords, request bodies, or sensitive field values.
- [ ] Add rate limits for login, expensive queries, exports, and uploads.
- [ ] Configure explicit CORS allow-lists where needed; never use wildcard origins with credentials.
- [ ] Document TLS/reverse-proxy deployment and test graceful shutdown/in-flight requests.
- [ ] Review Wails origins, navigation policy, external URL handling, asset serving, and bridge exposure.
- [ ] Do not expose privileged Go methods, raw DB access, or arbitrary filesystem access to the frontend.
- [ ] Keep WebKit sandbox bypass strictly in the documented local development path; never production.
- [ ] Protect frontend credentials; avoid long-lived bearer secrets in localStorage. Prefer secure platform storage or short-lived sessions.
- [ ] Add CSP/security headers for web frontend and review XSS/unsafe HTML/dependency risks.

## 8. Jobs and background processing

- [ ] Verify legal job states: queued, running, succeeded, failed, cancelled.
- [ ] Complete worker/dispatcher lifecycle with bounded concurrency, graceful shutdown, leases/heartbeats, and crash recovery.
- [ ] Implement cooperative cancellation, retry/backoff/max attempts, and dead-letter/failed state.
- [ ] Require registered handler names; never execute arbitrary client-provided code/task names.
- [ ] Make handlers idempotent or deduplicate retries; authorize job creation/list/read/cancel and enforce ownership.
- [ ] Re-check authorization when a job executes.
- [ ] Bound input/result sizes and redact secrets in stored payloads/logs.
- [ ] Add progress reporting, duration/queue metrics, safe result retrieval, and load tests.

## 9. Artifact and file storage

- [ ] Implement artifact service/repository for upload, download, metadata, delete, and listing.
- [ ] Enforce upload size/type limits and inspect actual content; do not trust filename or MIME type.
- [ ] Generate server-side storage keys; prevent path traversal, arbitrary filesystem access, and overwrite attacks.
- [ ] Store files outside executable/static roots with restrictive permissions.
- [ ] Enforce per-artifact authorization including download; record checksum, size, owner, and timestamps.
- [ ] Define scanning/quarantine policy and recovery when DB metadata and file writes disagree.
- [ ] Add safe orphan cleanup and retention policy.
- [ ] Consider an S3-compatible driver only when a real deployment requirement exists.

## 10. Database operations and reliability

- [ ] Verify parameterized queries everywhere; restrict dynamic SQL to reviewed schema-management code.
- [ ] Verify foreign keys, unique constraints, and required indexes for framework relationships and identifiers.
- [ ] Add repository transactions for multi-entity operations.
- [ ] Review indexes against actual query plans for documents, metadata, sessions, audit, migrations, and jobs.
- [ ] Configure PostgreSQL pool lifetime/idle lifetime and validate pool sizing.
- [ ] Document/test SQLite single-writer behavior and busy/locked handling.
- [ ] Add bounded query contexts/timeouts and separate liveness from database readiness.
- [ ] Verify all owned DB resources close correctly and shutdown is safe.
- [ ] Implement and exercise SQLite/PostgreSQL backup and restore; protect database/data directories with restrictive permissions.

## 11. Frontend and developer experience

- [x] Focused frontend API modules with shared HTTP/Wails client and compatibility exports.
- [x] Reusable metadata-driven document workspace and resource browser.
- [x] DocType-aware list formatting, filtering, and resource-specific workspace tabs.
- [ ] Verify Single DocType 404/error behavior on both HTTP and Wails transports.
- [ ] Add consistent expired-session, forbidden, network-error, and timeout handling across all routes.
- [ ] Add permission-aware UI states without treating authorization failures as empty resource lists.
- [ ] Add frontend unit/component/E2E tests and desktop smoke tests.
- [ ] Keep API contracts generated/type-checked from one source where practical.
- [ ] Add frontend lint, tests, and build to CI.
- [ ] Reconcile README and developer docs with actual routes, services, and package boundaries.

## 12. Configuration, deployment, and operations

- [ ] Verify local config, DB dumps, artifact data, tokens, and private keys are never committed; inspect Git history for accidental secrets.
- [ ] Ignore local config and commit sanitized examples only.
- [ ] Require strong production secrets from environment/secret manager; no sample/default credentials.
- [ ] Validate production configuration strictly: public bind requires auth, production auto-migration is disabled, storage paths are safe, and required secrets exist.
- [ ] Add explicit environment mode with secure production defaults and development-only overrides.
- [ ] Redact secrets from diagnostics and configuration errors.
- [ ] Document secret rotation, credential revocation, TLS/reverse proxy, firewall, service account, file permissions, backups, and upgrades.
- [ ] Add structured logs and metrics for HTTP, DB, jobs, migrations, hooks, and Runtime operations.
- [ ] Add safe health/readiness diagnostics and request correlation IDs.
- [ ] Add reproducible release builds, version metadata, SBOM, signed artifacts, and deployment examples.

## 13. Testing and quality gates

- [ ] Add tests for auth bypass, privilege escalation, role spoofing, IDOR, unauthorized metadata publication, and migration approval.
- [ ] Add concurrency/transaction tests for duplicate creation, simultaneous updates, submit/cancel races, and migration locks.
- [ ] Add end-to-end tests from HTTP/Wails through Runtime/services/repositories to the database.
- [ ] Run integration suites against SQLite and PostgreSQL.
- [ ] Test clean install, supported upgrades, interrupted migration, retry, recovery, backup, and restore.
- [ ] Add fuzz tests for metadata JSON, field values, query parsing, and migration-plan inputs.
- [ ] Add Go race detector, vet/static analysis, formatting, and security/dependency scanning to CI.
- [ ] Add frontend typecheck, lint, unit tests, and production build to CI.
- [ ] Report coverage and focus on security, transaction, and migration branches rather than a vanity percentage.
- [ ] Add browser E2E and desktop smoke tests on supported platforms.
- [ ] Establish and retain reproducible benchmark/load-test reports.

## 14. Performance

- [ ] Establish benchmarks for metadata lookup, document validation/CRUD, permissions, jobs listing, schema introspection, and migration planning.
- [ ] Load-test concurrent HTTP reads/writes, authentication, document lifecycle, and job processing.
- [ ] Enforce bounded pagination and avoid unbounded collection reads.
- [ ] Profile N+1 reads in Link validation, child-table validation, document lists, and metadata dependency checks.
- [ ] Add indexes based on measured query plans on SQLite and PostgreSQL.
- [ ] Bound worker concurrency, queue capacity, request sizes, timeouts, and memory-intensive operations.
- [ ] Optimize caches, prepared statements, serialization, or compression only when benchmarks demonstrate a benefit.

## 15. Documentation

- [ ] Reconcile README architecture diagram and project structure with current package boundaries and shared Runtime wiring.
- [ ] Document implemented, partial, and planned functionality accurately.
- [ ] Document authentication/principal/role resolution, permission evaluation, API errors/pagination, document lifecycle, hook transaction semantics, and migration recovery.
- [ ] Document physical DocType storage, table naming, system tables, and supported field/child-table behavior.
- [ ] Document SQLite/PostgreSQL differences, production configuration, backup/restore, upgrades, artifact storage, and known limitations.
- [ ] Fill architecture documentation and add ADRs for auth, physical storage, permission semantics, transactions, and migration guarantees.
- [ ] Add contributor guide and local development troubleshooting.

## 16. Recommended implementation order

1. [ ] **Physical document storage:** trace CRUD/list/link paths; remove generic document persistence if still reachable; verify child and Single DocTypes.
2. [ ] **Security and authorization:** trusted principal, production auth defaults, deny-by-default and deterministic role semantics.
3. [ ] **Data integrity:** transaction boundaries, optimistic concurrency, naming uniqueness, Link/child validation, persistent audit.
4. [ ] **Metadata and migrations:** publication lifecycle, atomic registry refresh, authenticated approval, locks, crash recovery.
5. [ ] **API and operations:** request limits/timeouts/rate limits, secure credentials for third-party clients, logs, readiness, backup/restore.
6. [ ] **Jobs and artifacts:** finish worker lifecycle and secure file operations according to product scope.
7. [ ] **Verification:** SQLite/PostgreSQL integration, race/security tests, frontend and desktop E2E.
8. [ ] **Release readiness:** docs, deployment checks, CI security gates, packaging, measured performance.

## 17. Phase 2 definition of done

- [ ] Every production operation requires a valid authenticated principal unless explicitly public.
- [ ] No client can assign itself a role, owner, or privileged identity.
- [ ] Every document and metadata operation is authorized in shared services.
- [ ] Permission changes and credential revocations take effect as documented.
- [ ] Ordinary DocTypes use physical tables with no unintended generic document-storage fallback.
- [ ] Document mutations and lifecycle transitions are transactionally consistent and concurrency-safe.
- [ ] Audit records identify actor and outcome without storing secrets.
- [ ] Metadata publication and migrations are authorized, locked, recoverable, and tested.
- [ ] SQLite and PostgreSQL integration suites pass.
- [ ] HTTP and Wails adapters enforce equivalent security behavior.
- [ ] Backup and restore have been exercised successfully.
- [ ] Jobs and artifact capabilities are either production-ready or explicitly excluded from the release scope.
- [ ] CI runs formatting, tests, vet/static analysis, frontend checks, race/security checks, and dependency scanning.
- [ ] Documentation reflects shipped behavior and remaining limitations.

---

## Review notes

- The previous TODO was based on `main` at `101f831` (2026-12-12) and contained stale findings: Runtime wiring, password/session authentication, and the frontend document workspace have since been added.
- The current source has both physical and generic document methods. This TODO intentionally leaves generic-storage removal open until all runtime call paths and tests are traced.
- A present service/schema/UI is not proof of complete production behavior. Items involving production security, transactions, migrations, PostgreSQL, audit persistence, jobs, and artifacts remain open until verified end to end.
