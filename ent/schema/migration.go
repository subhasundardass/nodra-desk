package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Migration stores the history of metadata-driven schema changes,
// including their preview, approval, execution status and errors.
type Migration struct {
	ent.Schema
}

// Fields defines the persistent migration record.
func (Migration) Fields() []ent.Field {
	return []ent.Field{
		field.String("migration_id").
			NotEmpty().
			Unique(),

		field.String("doctype").NotEmpty(),
		field.String("table_name").NotEmpty(),

		field.Enum("status").
			Values("preview", "approved", "executed", "failed").
			Default("preview"),

		field.JSON("plan", map[string]any{}),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),

		field.Time("approved_at").
			Optional().
			Nillable(),

		field.Time("executed_at").
			Optional().
			Nillable(),

		field.String("error").
			Optional().
			Nillable(),
	}
}

// Indexes supports migration history queries by DocType and status.
func (Migration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("doctype", "created_at"),
		index.Fields("status", "created_at"),
	}
}
