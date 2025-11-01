package mcp

import (
	"context"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/plinx2/chat-app/domain"
)

type ToolKnowledge struct {
	km *domain.KnowledgeManager
}

func NewToolKnowledge(km *domain.KnowledgeManager) *ToolKnowledge {
	return &ToolKnowledge{km: km}
}

type KnowledgeToolInput struct {
	Query string `json:"query" jsonschema:"The query to search for knowledge"`
}

type Knowledge struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type KnowledgeToolOutput struct {
	Knowledge []*Knowledge `json:"knowledge" jsonschema:"The knowledge found"`
}

func (t *ToolKnowledge) Execute(ctx context.Context, req *mcp.CallToolRequest, input KnowledgeToolInput) (*mcp.CallToolResult, KnowledgeToolOutput, error) {
	knowledges, err := t.km.SearchKnowledge(ctx, input.Query)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
		}, KnowledgeToolOutput{}, err
	}
	output := KnowledgeToolOutput{
		Knowledge: make([]*Knowledge, len(knowledges)),
	}
	for i, knowledge := range knowledges {
		output.Knowledge[i] = &Knowledge{
			ID:        knowledge.ID,
			Title:     knowledge.Title,
			Content:   knowledge.Content,
			Tags:      knowledge.Tags,
			CreatedAt: knowledge.CreatedAt,
			UpdatedAt: knowledge.UpdatedAt,
		}
	}
	return &mcp.CallToolResult{
		IsError: false,
	}, output, nil
}

func (t *ToolKnowledge) Name() string {
	return "knowledge"
}

func (t *ToolKnowledge) Description() string {
	return "Search for knowledge"
}

func (t *ToolKnowledge) InputSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"query": {
				Type:        "string",
				Description: "The query to search for knowledge",
			},
		},
		Required: []string{"query"},
	}
}

func (t *ToolKnowledge) OutputSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"knowledge": {
				Type: "array",
				Items: &jsonschema.Schema{
					Type: "object",
					Properties: map[string]*jsonschema.Schema{
						"id": {
							Type: "string",
						},
						"title": {
							Type: "string",
						},
						"content": {
							Type: "string",
						},
						"tags": {
							Type: "array",
							Items: &jsonschema.Schema{
								Type: "string",
							},
						},
						"created_at": {
							Type:   "string",
							Format: "date-time",
						},
						"updated_at": {
							Type:   "string",
							Format: "date-time",
						},
					},
					Required: []string{"id", "title", "content", "tags", "created_at", "updated_at"},
				},
			},
		},
		Required: []string{"knowledge"},
	}
}

func (t *ToolKnowledge) Tool() (*mcp.Tool, mcp.ToolHandlerFor[KnowledgeToolInput, KnowledgeToolOutput]) {
	return &mcp.Tool{
		Name:         t.Name(),
		Description:  t.Description(),
		InputSchema:  t.InputSchema(),
		OutputSchema: t.OutputSchema(),
	}, t.Execute
}
