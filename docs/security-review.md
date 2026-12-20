# Nodra Desk Security Review

Branch: `nodra-security`
Baseline: merged `home` branch on 2026-12-20.

This document separates protections visible in the code from controls that still require verification. It is not a penetration-test report or a production security certification.

## Applied in this branch

- Login endpoint throttling: at most 10 attempts per source IP in a rolling fixed one-minute window. The in-memory table is bounded to 10,000 active source entries.
- The limiter uses the connection's remote address and does not trust caller-supplied `X-Forwarded-For`.
- The public HTTP route allowlist is restricted to `GET /healthz` and `POST /api/v1/auth/login`. Obsolete Jobs exceptions were removed.
- Background job listing, enqueueing, inspection, cancellation, and schedule management are restricted to users with the built-in Administrator role.
- DocType validation and migration-plan endpoints are restricted to Administrators; publishing already had this restriction.
- HTTP API responses receive `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, and `Cache-Control: no-store`.
- The embedded Wails frontend receives a restrictive Content Security Policy and browser security headers from the asset-server middleware. This protects loaded content but is not a native WebView navigation policy.
- Desktop bearer tokens are held in frontend module memory rather than persisted in WebView storage; browser sessions continue using `sessionStorage`.
- Unauthorized API responses clear the in-memory desktop token as well as browser session metadata.
- Profile updates reject inactive accounts at the authentication service layer.
- HTTP server defaults now include read-header, read, write, and idle timeouts plus a 32 KiB maximum header size.
- Unit tests cover login throttling, allowlist behavior, HTTP security headers, and the desktop asset CSP/security headers.

## Existing protections confirmed by source review

- Passwords are hashed with Argon2id using per-password random salts.
- Session tokens are generated from cryptographically secure random bytes; only SHA-256 token hashes are stored.
- Sessions are database-backed, expire after 24 hours, and are checked against the current active user.
- Password changes revoke all sessions in the same database transaction as the password update.
- HTTP routes authenticate using bearer sessions; the public allowlist is explicit.
- Runtime document/method calls derive roles from the authenticated database user, not request-body role values.
- Browser sessions store bearer tokens in `sessionStorage`, not `localStorage`; the desktop frontend keeps its token in module memory to reduce token extraction through WebView storage.
- Document request bodies have a 1 MiB limit and reject unknown/trailing JSON fields.

## High-priority verification still required

1. **Authorization coverage:** test every HTTP route and every registered method for missing/insufficient permissions, especially metadata publish/validate/migration, background jobs, links, submit/cancel, and custom methods. Confirm no method can bypass resource permissions.
2. **Desktop trust boundary:** source review confirms the exposed desktop service methods that read or mutate account/application data validate the supplied session token, and runtime calls replace caller-supplied roles with roles loaded from the authenticated user. Wails `AllowSimpleEventEmit` remains at its secure default (`false`). However, the current app does not explicitly configure a navigation-origin allowlist, and the asset CSP alone does not prove that external navigation or arbitrary local-process invocation is blocked. Verify those behaviors in the packaged WebView on each supported OS before production; do not treat this as closed.
3. **Production network exposure:** the default HTTP bind is loopback, but configuration can change it. Any non-loopback deployment must terminate TLS, restrict network access, and configure trusted proxy behavior deliberately.
4. **Rate limiting deployment:** the current limiter is process-local and per source IP. Add shared storage or edge rate limiting if multiple server instances are deployed. If behind a proxy, preserve the current safe behavior until trusted proxy IP ranges are explicitly configured.
5. **Account lifecycle:** no user provisioning, role-assignment, deactivation, or administrator bootstrap command/API was found in the reviewed CLI/HTTP surface. Verify how the first administrator is created and how account/role changes are performed operationally before production. Any future management flow must restrict privilege grants to Administrators and revoke sessions when an account is deactivated or its roles change.
6. **Security audit trail:** `platform/audit` currently contains only an entry model, a repository interface, and a validation service; it has no concrete database repository and is not wired into authentication, document mutations, or metadata publication. Implement durable audit events for successful/failed logins, logout, password changes, account/role/permission changes, document mutations, and privileged metadata changes. Never log passwords, bearer tokens, or sensitive field values.
7. **Dependency and build security:** run Go vulnerability scanning and dependency review; pin and review CI actions; verify frontend dependency audit and lockfile integrity.
8. **Data protection and operations:** verify database/file permissions, backup encryption and restore procedures, secret handling, production logging, and patch/upgrade policy.
9. **Session policy:** review 24-hour session lifetime, concurrent session controls, and whether idle timeout or administrative session revocation is required.
10. **Browser security:** review the complete frontend for XSS sinks and unsafe HTML rendering. The desktop CSP reduces script injection risk, but does not replace an XSS review; an active script can still perform actions through the authenticated desktop bridge.

## Not claimed as implemented

- Multi-factor authentication.
- HTTPS/TLS termination inside the Go application.
- CSRF token protection. The HTTP API currently uses explicit bearer authorization headers rather than ambient cookies; reassess if cookie authentication is introduced.
- Database encryption at rest.
- Centralized/distributed rate limiting.
- Complete immutable security audit logging. The current `platform/audit` package is an unwired abstraction, not an operational audit trail.
- A completed penetration test or formal security certification.

## Validation

The GitHub Actions test workflow was queued after the initial security changes. Do not treat the changes as verified until that workflow completes successfully and the remaining verification items above have been tested.
