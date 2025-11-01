package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

// Knowledge holds the schema definition for the Knowledge entity.
type Knowledge struct {
	ent.Schema
}

// Fields of the Knowledge.
func (Knowledge) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Unique().
			Immutable(),
		field.String("title").
			NotEmpty().
			MaxLen(500),
		field.Text("content").
			NotEmpty(),
		field.Strings("tags").
			Default([]string{}),
		field.Other("embedding", pgvector.Vector{}).
			SchemaType(map[string]string{
				dialect.Postgres: "vector(768)",
			}).
			Comment("Vector embedding stored as pgvector"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Indexes of the Knowledge.
func (Knowledge) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("embedding").Annotations(
			entsql.IndexType("hnsw"),
			entsql.OpClass("vector_l2_ops"),
		),
		index.Fields("tags"),
	}
}
