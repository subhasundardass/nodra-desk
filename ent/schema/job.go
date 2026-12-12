package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"time"
)

type Job struct{ ent.Schema }

func (Job) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(), field.String("status").Default("queued"), field.JSON("input", map[string]any{}),
		field.JSON("result", map[string]any{}).Optional(), field.String("error").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(), field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Job) Edges() []ent.Edge    { return []ent.Edge{edge.To("artifacts", Artifact.Type)} }
func (Job) Indexes() []ent.Index { return []ent.Index{index.Fields("status", "created_at")} }
