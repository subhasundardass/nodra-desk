package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// FrameworkMigration records an ordered framework or metadata migration.
type FrameworkMigration struct{ ent.Schema }

func (FrameworkMigration) Fields() []ent.Field {
	return []ent.Field{
		field.String("key").NotEmpty().Unique(),
		field.String("checksum").NotEmpty(),
		field.String("state").NotEmpty(),
		field.String("error").Optional(),
		field.Time("started_at").Default(time.Now).Immutable(),
		field.Time("applied_at").Optional().Nillable(),
	}
}
