package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// MessageFile holds the schema definition for the MessageFile entity.
type MessageFile struct {
	ent.Schema
}

// Fields of the ChatMessage.
func (MessageFile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("message_id", uuid.UUID{}),
		field.String("name").
			NotEmpty(),
		field.String("mime_type").
			NotEmpty(),
		field.String("loc").
			NotEmpty(),
	}
}

// Edges of the MessageFile.
func (MessageFile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("message", ChatMessage.Type).
			Ref("files").
			Field("message_id").
			Unique().
			Required(),
	}
}

// Indexes of the ChatMessage.
func (MessageFile) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("message_id"),
	}
}
