# Physical DocType persistence

The published DocType definition is the source of truth for each physical
`tbl_<doctype>` table, its scalar columns, field types, searchable fields, and
allowed filters. Document persistence is SQL-only; there is no generic document
table or storage resolver.

For supported stored DocTypes, the runtime performs:

- Create, Get, Update, Delete, Submit, and Cancel against the physical table.
- List, count, filter, search, sorting, and pagination against physical columns
  for non-Single DocTypes.
- Link-option search against the target DocType's physical table.
- Optimistic concurrency checks using the framework `revision` column.
- Name-series allocation and document insertion in one SQL transaction.

All SQL values are bound parameters. Identifiers are derived from validated
published metadata, not request-supplied SQL fragments.

## Single DocTypes

A Single DocType uses its own physical `tbl_<doctype>` table and exactly one
record. Its record name is fixed to the DocType name; callers do not choose a
record name. Create, Get, Update, Delete, Submit, and Cancel operate on that
record. Single DocTypes do not support List or Link-option lookup.

## Child Table fields

DocTypes containing a `Table` field are explicitly rejected by physical CRUD
and metadata migration planning until physical child-row persistence is
implemented. They are never redirected to a generic document store. Existing
child-table data requires an explicit migration before the DocType can move to
the physical-only model.
