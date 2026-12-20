# Physical DocType persistence

The runtime uses the generated `tbl_<doctype>` table for DocTypes whose fields are
all scalar. The published DocType definition is the source of truth for the table,
column names, field types, searchable fields, and allowed filters.

For scalar and Single DocTypes, the runtime performs:

- Create, Get, Update, Delete, Submit, and Cancel against the physical table.
- List, count, filter, search, sorting, and pagination against physical columns
  for non-Single DocTypes.
- Link-option search against the target DocType's physical table.
- Optimistic concurrency checks using the framework `revision` column.

All SQL values are bound parameters. Identifiers are derived from validated
published metadata, not request-supplied SQL fragments.

## Single DocTypes

A Single DocType uses its own physical `tbl_<doctype>` table and exactly one
record. Its record name is fixed to the DocType name; callers do not choose a
record name. Create, Get, Update, Delete, Submit, and Cancel operate on that
record. Single DocTypes do not support List or Link-option lookup.

## Child Table compatibility

A DocType containing a `Table` field still uses the generic compatibility
persistence path for CRUD, list, and Link lookup. Physical child-row ownership
columns and indexes are not implemented yet. This fallback does not apply to
Single DocTypes.
