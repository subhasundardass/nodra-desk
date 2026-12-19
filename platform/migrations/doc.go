// Package migration coordinates metadata changes with physical database
// schema migrations.
//
// Responsibilities:
//   - Convert DocType definitions into desired physical schemas.
//   - Inspect existing database tables.
//   - Generate migration previews.
//   - Require explicit approval before executing migrations.
//   - Coordinate schema migration execution.
//
// Migration history and persistent approval records will be handled by
// the migration repository layer.
//
// This package does not execute arbitrary SQL from metadata.
package migrations
