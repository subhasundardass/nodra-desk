package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Migration stores framework and DocType migration history.
type Migration struct {
	ent.Schema
}

// Fields defines the persistent migration record.
func (Migration) Fields() []ent.Field {
	return []ent.Field{
		field.String("migration_id").
			NotEmpty().
			Unique(),

		field.Enum("scope").
			Values("framework", "doctype").
			Default("doctype"),

		field.String("doctype").
			Optional().
			Nillable(),

		field.String("table_name").
			Optional().
			Nillable(),

		field.String("checksum").
			Optional().
			Nillable(),

		field.Enum("status").
			Values("preview", "approved", "executed", "failed").
			Default("preview"),

		field.JSON("plan", map[string]any{}),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),

		field.Time("started_at").
			Optional().
			Nillable(),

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

// Indexes supports migration history queries.
func (Migration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("scope", "created_at"),
		index.Fields("doctype", "created_at"),
		index.Fields("status", "created_at"),
	}
}
