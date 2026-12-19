# Physical DocType persistence

The runtime uses the generated `tbl_<doctype>` table for DocTypes whose fields are
all scalar. The published DocType definition is the source of truth for the table,
column names, field types, searchable fields, and allowed filters.

For scalar DocTypes, the runtime performs:

- Create, Get, Update, Delete, Submit, and Cancel against the physical table.
- List, count, filter, search, sorting, and pagination against physical columns.
- Link-option search against the target DocType's physical table.
- Optimistic concurrency checks using the framework `revision` column.

All SQL values are bound parameters. Identifiers are derived from validated
published metadata, not request-supplied SQL fragments.

## Child Table compatibility

A DocType containing a `Table` field still uses the existing generic document
persistence path for CRUD, list, and Link lookup. This is intentional: the current
schema mapper records child relationships but does not yet create the required
physical child-row ownership columns and indexes. Routing such a DocType to scalar
physical CRUD would silently discard its child rows, so the runtime keeps the
existing behavior until physical child-row storage is implemented.

This compatibility path is temporary; it is not a second business DocType model.
The published DocType definition remains authoritative for both paths.
