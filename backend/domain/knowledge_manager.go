package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/plinx2/chat-app/domain/knowledge"
)

type KnowledgeManager struct {
	knowledge knowledge.Repository
	embedder  Embedder
}

func NewKnowledgeManager(knowledge knowledge.Repository, embedder Embedder) *KnowledgeManager {
	return &KnowledgeManager{knowledge: knowledge, embedder: embedder}
}

func (k *KnowledgeManager) AddKnowledge(ctx context.Context, knowledge *knowledge.Knowledge) (*knowledge.Knowledge, error) {
	knowledge.ID = uuid.New().String()
	knowledge.CreatedAt = time.Now()
	knowledge.UpdatedAt = time.Now()
	embedding, err := k.embedder.EmbedForDocument(ctx, knowledge.Title, knowledge.Content)
	if err != nil {
		return nil, err
	}
	knowledge, err = k.knowledge.Create(ctx, knowledge, embedding)
	if err != nil {
		return nil, err
	}
	return knowledge, nil
}

func (k *KnowledgeManager) UpdateKnowledge(ctx context.Context, knowledge *knowledge.Knowledge) (*knowledge.Knowledge, error) {
	knowledge.UpdatedAt = time.Now()
	embedding, err := k.embedder.EmbedForDocument(ctx, knowledge.Title, knowledge.Content)
	if err != nil {
		return nil, err
	}
	knowledge, err = k.knowledge.Update(ctx, knowledge, embedding)
	if err != nil {
		return nil, err
	}
	return knowledge, nil
}

func (k *KnowledgeManager) DeleteKnowledge(ctx context.Context, knowledgeID string) error {
	return k.knowledge.Delete(ctx, knowledgeID)
}

func (k *KnowledgeManager) ListKnowledge(ctx context.Context, options knowledge.ListOptions) ([]*knowledge.Knowledge, error) {
	return k.knowledge.List(ctx, options)
}

func (k *KnowledgeManager) SearchKnowledge(ctx context.Context, query string) ([]*knowledge.Knowledge, error) {
	embedding, err := k.embedder.EmbedForQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	knowledges, err := k.knowledge.Search(ctx, embedding, 10)
	if err != nil {
		return nil, err
	}
	return knowledges, nil
}

func (k *KnowledgeManager) CountKnowledge(ctx context.Context, options knowledge.ListOptions) (int, error) {
	return k.knowledge.Count(ctx, options)
}
