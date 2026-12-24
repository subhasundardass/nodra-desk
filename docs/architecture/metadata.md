# DocType metadata architecture

## Purpose

A DocType is the metadata definition for a business record type. It describes the record's fields and selected behavior so the runtime can validate, authorize, persist, query, and render documents consistently.

The metadata subsystem is implemented in `platform/metadata`.

## Definition shape

A definition currently includes identity and organization (`name`, `module`, optional `description`); naming (`naming_rule`, `naming_series`, and `naming_field`); behavior flags (`is_submittable`, `is_child`, `is_single`, `is_tree`, and `is_virtual`); display/search hints (`title_field`, `search_fields`); ordered `fields`; and optional `workflow` metadata.

Each field describes its `fieldname`, `label`, `fieldtype`, optional `options`, required/read-only/hidden behavior, dependencies, list/filter visibility, precision, and default.

Field names use lower snake_case. DocType names use a validated identifier format. Framework-reserved names such as `id`, `owner`, timestamps, `revision`, and `docstatus` cannot be used as custom field names.

## Built-in field types

| Field type | Meaning / storage role |
| --- | --- |
| `Data` | Short text |
| `SmallText` | Short/medium text |
| `Text` | Long text |
| `Link` | Reference to another DocType |
| `Date` | Calendar date |
| `Select` | Enumerated text value |
| `Table` | Child-table relationship |
| `Int` | Integer |
| `Float` | Floating-point number |
| `Currency` | Decimal amount |
| `Check` | Boolean |
| `Datetime` | Timestamp |
| `JSON` | JSON value |

Field types have a registered kind (scalar, relation, or child table), logical schema type, storage type, and search/filter capabilities. Custom field types may be registered only as scalar or relation types; custom child-table storage is not supported by the current field-type registration contract.

## Validation and normalization

Definitions are normalized before validation and publication. Validation checks identifier syntax, unique field names, reserved names, supported field types, field options, naming configuration, and workflow metadata constraints.

Treat metadata as untrusted input. Never concatenate a client-provided field name, table name, sort expression, or filter expression directly into SQL. Schema identifiers must be derived from validated definitions and quoted by the schema/storage layer. Values must be bound parameters.

## Publication and runtime snapshots

The metadata repository persists published revisions and their checksums. The metadata service:

1. Normalizes and validates a submitted definition.
2. Persists a new published revision through the repository.
3. Reloads the published catalog.
4. Builds a validated immutable snapshot.
5. Replaces the active in-memory registry snapshot.

Runtime readers use the active snapshot, so they do not need to reconstruct definitions for every request. A failed refresh is reported; do not assume publication and runtime refresh are the same operation.

The CLI separates metadata publication from physical schema synchronization. After publishing a definition that changes storage structure, run `nodra db migrate`.

## Naming rules

The metadata contract supports `series` (a pattern containing one consecutive group of `#` placeholders), `field` (a declared visible/editable field of an allowed type), and `hash` (a generated hash-based name). The runtime resolves the document name before persistence and applies defaults from the published definition.

## Workflow metadata versus lifecycle execution

A definition can describe workflow states and transitions, including role lists. This metadata is useful for describing the intended process and presenting it in the UI.

Do not assume that the presence of workflow transition metadata means arbitrary transitions are executed by the runtime. The currently implemented generic lifecycle operations are Draft/Submitted/Cancelled document status with Submit and Cancel operations. A separate transition engine must be implemented and tested before custom workflow transitions can be described as executable.

## Permissions

Role access is defined only in persisted `Role.Permissions`, managed through the Role Permissions interface. DocType metadata does not contain access-control rules. Runtime authorization checks the authenticated user's assigned roles against those persisted grants for read, create, update, delete, submit, and cancel. A grant from any assigned role is sufficient.

The HTTP transport loads roles and permission grants from the authenticated server-side session. Never trust role names or grants supplied by the client. Hiding a button or route in the frontend is not sufficient protection.

## UI guidance

The frontend should render metadata through shared field and document components. Custom modules should follow [the UI design system guide](../ui-design-system.md), not implement their own visual interpretation of common field types.
