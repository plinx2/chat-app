package knowledge

import "context"

type ListOptions struct {
	IDs   []string
	Tags  []string
	Limit int
	Page  int
}

type Repository interface {
	List(ctx context.Context, options ListOptions) ([]*Knowledge, error)
	Search(ctx context.Context, embedding []float32, limit int) ([]*Knowledge, error)
	Count(ctx context.Context, options ListOptions) (int, error)
	Create(ctx context.Context, knowledge *Knowledge, embedding []float32) (*Knowledge, error)
	Update(ctx context.Context, knowledge *Knowledge, embedding []float32) (*Knowledge, error)
	Delete(ctx context.Context, id string) error
}
