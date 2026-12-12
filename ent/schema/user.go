package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"time"
)

type User struct{ ent.Schema }

func (User) Fields() []ent.Field {
	return []ent.Field{field.String("email").NotEmpty().Unique(), field.String("password_hash").NotEmpty().Sensitive(), field.Bool("active").Default(true), field.Time("created_at").Default(time.Now).Immutable()}
}
func (User) Edges() []ent.Edge {
	return []ent.Edge{edge.To("roles", Role.Type), edge.To("sessions", Session.Type)}
}
