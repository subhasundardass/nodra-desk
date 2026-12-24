# Phase 1 metadata API (historical contract)

> **Status:** This page preserves the original Phase 1 catalog/validation/migration-preview API contract. It is a phase-specific reference, not a complete description of the current API surface. Check the current HTTP route implementation and the [README API overview](../README.md) before relying on these routes for a new integration.

## Original scope

Phase 1 introduced a metadata catalog for published DocTypes and read/validation/migration-preview operations. It did not implement runtime DocType authoring, reviewed schema migration execution, or the full document API.

The examples below document that original API shape and should be treated as historical unless confirmed against the current server.

## Original endpoints

### List published DocTypes

`GET /api/v1/meta/doctypes`

Originally returned published DocTypes in name order, with a versioned definition and checksum.

### Get one published DocType

`GET /api/v1/meta/doctypes/{name}`

Originally returned one published definition and its catalog version.

### Validate a definition

`POST /api/v1/meta/doctypes/validate`

Originally normalized and validated a submitted definition without publishing it.

### Preview a migration

`POST /api/v1/meta/doctypes/{name}/migration-plan`

Originally compared a proposed definition with the current published revision and returned an advisory migration plan. It did not execute DDL.

## Historical metadata notes

DocType metadata supports identity, naming, lifecycle flags, title/search fields, fields, and workflow metadata. Access permissions are managed separately through Role.Permissions. The built-in field types are now documented in [Metadata architecture](architecture/metadata.md).

Metadata publication and DocType schema synchronization are separate operations. See [Storage architecture](architecture/storage.md) for the current storage contract.

## Verification before using this contract

Before building a client against this page:

1. Inspect `internal/transport/http/metadata.go` and the current route registration.
2. Confirm the current authentication middleware and request size limits.
3. Confirm response envelopes and error status codes.
4. Confirm the currently supported field types and metadata properties.
5. Run the relevant HTTP route tests.

Do not assume an old example response or route is current merely because it remains in this historical reference.
