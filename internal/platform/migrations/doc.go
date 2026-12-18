// Package migrations coordinates approved metadata changes with
// physical database schema migrations.
//
// Responsibilities:
//   - Convert DocType definitions into desired physical schemas.
//   - Inspect existing database tables.
//   - Generate migration previews.
//   - Persist migration records and approval state.
//   - Coordinate approved schema migration execution.
//
// This package does not execute arbitrary SQL from metadata.
package migrations
