package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Role struct{ ent.Schema }

func (Role) Fields() []ent.Field {
	return []ent.Field{field.String("name").NotEmpty().Unique(), field.JSON("permissions", []string{}).Default([]string{})}
}
func (Role) Edges() []ent.Edge { return []ent.Edge{edge.From("users", User.Type).Ref("roles")} }
