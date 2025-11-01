package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plinx2/chat-app/domain"
	"github.com/plinx2/chat-app/domain/knowledge"
)

type HandlerKnowledge struct {
	km *domain.KnowledgeManager
}

func NewHandlerKnowledge(km *domain.KnowledgeManager) *HandlerKnowledge {
	return &HandlerKnowledge{km: km}
}

type ListKnowledgeRequest struct {
	Tags  []string `query:"tags"`
	Limit int      `query:"limit" default:"10"`
	Page  int      `query:"page" default:"1"`
}

type ListKnowledgeResponse struct {
	Body struct {
		Items []Knowledge `json:"items" nullable:"false"`
		Total int         `json:"total"`
	}
}

func (h *HandlerKnowledge) ListKnowledge(api huma.API, prefix string) {
	huma.Get(
		api,
		prefix,
		func(ctx context.Context, req *ListKnowledgeRequest) (*ListKnowledgeResponse, error) {
			options := knowledge.ListOptions{
				Tags:  req.Tags,
				Limit: req.Limit,
				Page:  req.Page,
			}

			knowledges, err := h.km.ListKnowledge(ctx, options)
			if err != nil {
				return nil, err
			}
			total, err := h.km.CountKnowledge(ctx, options)
			if err != nil {
				return nil, err
			}

			items := make([]Knowledge, len(knowledges))
			for i, knowledge := range knowledges {
				items[i] = Knowledge{}.FromEntity(knowledge)
			}

			return &ListKnowledgeResponse{
				Body: struct {
					Items []Knowledge `json:"items" nullable:"false"`
					Total int         `json:"total"`
				}{
					Items: items,
					Total: total,
				},
			}, nil
		},
		func(o *huma.Operation) {
			o.Description = "List knowledge"
			o.Tags = []string{"knowledge"}
		},
	)
}

type CreateKnowledgeRequest struct {
	Body struct {
		Title   string   `json:"title" minLength:"1"`
		Content string   `json:"content" minLength:"1"`
		Tags    []string `json:"tags"`
	}
}

type CreateKnowledgeResponse struct {
	Body struct {
		Knowledge Knowledge `json:"knowledge"`
	}
}

func (h *HandlerKnowledge) CreateKnowledge(api huma.API, prefix string) {
	huma.Post(
		api,
		prefix,
		func(ctx context.Context, req *CreateKnowledgeRequest) (*CreateKnowledgeResponse, error) {
			k := &knowledge.Knowledge{
				Title:   req.Body.Title,
				Content: req.Body.Content,
				Tags:    req.Body.Tags,
			}
			created, err := h.km.AddKnowledge(ctx, k)
			if err != nil {
				return nil, err
			}
			return &CreateKnowledgeResponse{Body: struct {
				Knowledge Knowledge `json:"knowledge"`
			}{Knowledge: Knowledge{}.FromEntity(created)}}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Create a new knowledge"
			o.Tags = []string{"knowledge"}
		},
	)
}

type UpdateKnowledgeRequest struct {
	ID   string `path:"id"`
	Body struct {
		Knowledge Knowledge `json:"knowledge"`
	}
}

type UpdateKnowledgeResponse struct {
	Body struct {
		Knowledge Knowledge `json:"knowledge"`
	}
}

func (h *HandlerKnowledge) UpdateKnowledge(api huma.API, prefix string) {
	huma.Put(
		api,
		prefix+"/{id}",
		func(ctx context.Context, req *UpdateKnowledgeRequest) (*UpdateKnowledgeResponse, error) {
			knowledge := req.Body.Knowledge.ToEntity()
			updated, err := h.km.UpdateKnowledge(ctx, knowledge)
			if err != nil {
				return nil, err
			}
			return &UpdateKnowledgeResponse{Body: struct {
				Knowledge Knowledge `json:"knowledge"`
			}{Knowledge: Knowledge{}.FromEntity(updated)}}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Update a knowledge"
			o.Tags = []string{"knowledge"}
		},
	)
}

type GetKnowledgeRequest struct {
	ID string `path:"id"`
}

type GetKnowledgeResponse struct {
	Body struct {
		Knowledge Knowledge `json:"knowledge"`
	}
}

func (h *HandlerKnowledge) GetKnowledge(api huma.API, prefix string) {
	huma.Get(
		api,
		prefix+"/{id}",
		func(ctx context.Context, req *GetKnowledgeRequest) (*GetKnowledgeResponse, error) {
			knowledges, err := h.km.ListKnowledge(ctx, knowledge.ListOptions{
				IDs:   []string{req.ID},
				Limit: 1,
			})
			if err != nil {
				return nil, err
			}
			if len(knowledges) == 0 {
				return nil, huma.Error404NotFound("knowledge not found")
			}
			return &GetKnowledgeResponse{Body: struct {
				Knowledge Knowledge `json:"knowledge"`
			}{Knowledge: Knowledge{}.FromEntity(knowledges[0])}}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Get a knowledge"
			o.Tags = []string{"knowledge"}
		},
	)
}

type DeleteKnowledgeRequest struct {
	ID string `path:"id"`
}

type DeleteKnowledgeResponse struct{}

func (h *HandlerKnowledge) DeleteKnowledge(api huma.API, prefix string) {
	huma.Delete(
		api,
		prefix+"/{id}",
		func(ctx context.Context, req *DeleteKnowledgeRequest) (*DeleteKnowledgeResponse, error) {
			if err := h.km.DeleteKnowledge(ctx, req.ID); err != nil {
				return nil, err
			}
			return &DeleteKnowledgeResponse{}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Delete a knowledge"
			o.Tags = []string{"knowledge"}
		},
	)
}
