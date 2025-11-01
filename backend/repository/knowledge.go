package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"github.com/plinx2/chat-app/domain/knowledge"
	"github.com/plinx2/chat-app/repository/ent"
	entknowledge "github.com/plinx2/chat-app/repository/ent/knowledge"
)

type RepositoryKnowledge struct {
	client *ent.Client
}

var _ knowledge.Repository = (*RepositoryKnowledge)(nil)

func NewRepositoryKnowledge(client *ent.Client) *RepositoryKnowledge {
	return &RepositoryKnowledge{client: client}
}

// List implements knowledge.Repository.
func (r *RepositoryKnowledge) List(ctx context.Context, options knowledge.ListOptions) ([]*knowledge.Knowledge, error) {
	query := r.queryKnowledge(options)
	if options.Limit > 0 {
		query = query.Limit(options.Limit)
	}
	if options.Page > 0 {
		query = query.Offset((options.Page - 1) * options.Limit)
	}
	query = query.Order(entknowledge.ByUpdatedAt(sql.OrderDesc()))
	knowledges, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	knowledgeList := make([]*knowledge.Knowledge, len(knowledges))
	for i, k := range knowledges {
		knowledgeList[i] = &knowledge.Knowledge{
			ID:        k.ID.String(),
			Title:     k.Title,
			Content:   k.Content,
			Tags:      k.Tags,
			CreatedAt: k.CreatedAt,
			UpdatedAt: k.UpdatedAt,
		}
	}
	return knowledgeList, nil
}

// Search implements knowledge.Repository.
func (r *RepositoryKnowledge) Search(ctx context.Context, embedding []float32, limit int) ([]*knowledge.Knowledge, error) {
	vector := pgvector.NewVector(embedding)
	query := r.client.Knowledge.Query().
		Order(func(s *sql.Selector) {
			s.AppendSelectExprAs(sql.ExprP(`embedding <-> $1`, vector), "distance")
			s.OrderBy(sql.Asc("distance"))
		}).
		Limit(limit)
	knowledges, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	knowledgeList := make([]*knowledge.Knowledge, len(knowledges))
	for i, k := range knowledges {
		knowledgeList[i] = &knowledge.Knowledge{
			ID:        k.ID.String(),
			Title:     k.Title,
			Content:   k.Content,
			Tags:      k.Tags,
			CreatedAt: k.CreatedAt,
			UpdatedAt: k.UpdatedAt,
		}
	}
	return knowledgeList, nil
}

// Count implements knowledge.Repository.
func (r *RepositoryKnowledge) Count(ctx context.Context, options knowledge.ListOptions) (int, error) {
	return r.queryKnowledge(options).Count(ctx)
}

func (r *RepositoryKnowledge) queryKnowledge(options knowledge.ListOptions) *ent.KnowledgeQuery {
	query := r.client.Knowledge.Query()
	if len(options.IDs) > 0 {
		ids := make([]uuid.UUID, len(options.IDs))
		for i, id := range options.IDs {
			ids[i] = uuid.MustParse(id)
		}
		query = query.Where(entknowledge.IDIn(ids...))
	}
	if len(options.Tags) > 0 {
		query = query.Where(func(s *sql.Selector) {
			s.Where(sql.ExprP(`tags @> ?`, options.Tags))
		})
	}
	return query
}

// Create implements knowledge.Repository.
func (r *RepositoryKnowledge) Create(ctx context.Context, knowledge *knowledge.Knowledge, embedding []float32) (*knowledge.Knowledge, error) {
	if knowledge.ID == "" {
		knowledge.ID = uuid.New().String()
	}
	_, err := r.client.Knowledge.Create().
		SetID(uuid.MustParse(knowledge.ID)).
		SetTitle(knowledge.Title).
		SetContent(knowledge.Content).
		SetTags(knowledge.Tags).
		SetEmbedding(pgvector.NewVector(embedding)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return knowledge, nil
}

// Update implements knowledge.Repository.
func (r *RepositoryKnowledge) Update(ctx context.Context, knowledge *knowledge.Knowledge, embedding []float32) (*knowledge.Knowledge, error) {
	_, err := r.client.Knowledge.UpdateOneID(uuid.MustParse(knowledge.ID)).
		SetTitle(knowledge.Title).
		SetContent(knowledge.Content).
		SetTags(knowledge.Tags).
		SetEmbedding(pgvector.NewVector(embedding)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return knowledge, nil
}

// Delete implements knowledge.Repository.
func (r *RepositoryKnowledge) Delete(ctx context.Context, id string) error {
	return r.client.Knowledge.DeleteOneID(uuid.MustParse(id)).Exec(ctx)
}
