package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"time"
)

type AppSetting struct{ ent.Schema }

func (AppSetting) Fields() []ent.Field {
	return []ent.Field{field.String("key").NotEmpty().Unique(), field.String("value"), field.Bool("secret").Default(false), field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now)}
}
