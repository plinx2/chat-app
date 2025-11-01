package domain

import "context"

type Embedder interface {
	EmbedForQuery(ctx context.Context, query string) ([]float32, error)
	EmbedForDocument(ctx context.Context, title string, document string) ([]float32, error)
}
