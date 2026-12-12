package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"time"
)

type Artifact struct{ ent.Schema }

func (Artifact) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(), field.String("media_type").Default("application/octet-stream"),
		field.String("storage_key").NotEmpty().Unique(), field.Int64("size").NonNegative(), field.String("checksum").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
func (Artifact) Edges() []ent.Edge {
	return []ent.Edge{edge.From("job", Job.Type).Ref("artifacts").Unique()}
}
func (Artifact) Indexes() []ent.Index { return []ent.Index{index.Fields("created_at")} }
