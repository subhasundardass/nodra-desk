package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// DocType stores the stable catalog identity and currently published revision.
type DocType struct{ ent.Schema }

func (DocType) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().Unique(),
		field.String("module").NotEmpty(),
		field.String("description").Default(""),
		field.Int("published_version").Default(0),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (DocType) Edges() []ent.Edge {
	return []ent.Edge{edge.To("revisions", DocTypeRevision.Type)}
}
