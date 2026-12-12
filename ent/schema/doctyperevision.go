package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DocTypeRevision is an immutable, checksummed snapshot of a DocType definition.
type DocTypeRevision struct{ ent.Schema }

func (DocTypeRevision) Fields() []ent.Field {
	return []ent.Field{
		field.Int("version").Positive(),
		field.String("state").NotEmpty(),
		field.String("checksum").NotEmpty(),
		field.JSON("definition", map[string]any{}),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("published_at").Optional().Nillable(),
	}
}

func (DocTypeRevision) Edges() []ent.Edge {
	return []ent.Edge{edge.From("doctype", DocType.Type).Ref("revisions").Unique().Required()}
}

func (DocTypeRevision) Indexes() []ent.Index {
	return []ent.Index{index.Fields("version").Edges("doctype").Unique()}
}
