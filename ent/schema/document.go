package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Document stores a business document and its field values.
type Document struct{ ent.Schema }

func (Document) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("doctype").NotEmpty(),
		field.String("owner").Default(""),
		field.JSON("values", map[string]any{}),
		field.Int("docstatus").Default(0),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Int("revision").Default(1),
	}
}

func (Document) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("doctype", "name").Unique(),
	}
}
