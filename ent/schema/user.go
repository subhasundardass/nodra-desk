package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type User struct{ ent.Schema }

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Default(""),
		field.String("email").NotEmpty().Unique(),
		field.String("phone").Default(""),
		field.String("timezone").Default("UTC"),
		field.String("language").Default("en"),
		field.String("profile_image").Default(""),
		field.String("password_hash").NotEmpty().Sensitive(),
		field.Bool("active").Default(true),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("roles", Role.Type),
		edge.To("sessions", Session.Type),
	}
}
