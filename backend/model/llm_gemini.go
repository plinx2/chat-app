package model

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/plinx2/chat-app/domain"
	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/domain/knowledge"
	"google.golang.org/genai"
)

type Gemini struct {
	client *genai.Client
	model  string
}

var _ domain.LLM = (*Gemini)(nil)

func NewGemini(ctx context.Context, opts ...func(*options)) (*Gemini, error) {
	options := &options{
		apiKey: "",
		model:  "gemini-2.5-flash",
	}
	for _, opt := range opts {
		opt(options)
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: options.apiKey,
	})
	if err != nil {
		return nil, err
	}
	return &Gemini{
		client: client,
		model:  options.model,
	}, nil
}

func (g *Gemini) Request(ctx context.Context, request domain.Request) (*domain.Response, error) {
	contents := []*genai.Content{}
	for _, message := range request.Memory {
		contents = append(contents, g.contentFromMessage(message))
	}
	contents = append(contents, g.contentFromKnowledges(request.Knowledges))

	contents = append(contents, g.contentFromMessage(&chat.Message{
		Role:    chat.RoleUser,
		Content: request.Content,
		Files:   request.Files,
	}))

	response, err := g.client.Models.GenerateContent(ctx, g.model, contents, &genai.GenerateContentConfig{})
	if err != nil {
		return nil, err
	}
	text := response.Text()
	slog.Info("Gemini response", "sessionID", request.SessionID, "text", text)
	return &domain.Response{
		Messages: []*chat.Message{
			{
				ID:        uuid.New().String(),
				SessionID: request.SessionID,
				Role:      chat.RoleSystem,
				Content:   text,
				CreatedAt: time.Now(),
			},
		},
	}, nil
}

func (g *Gemini) role(role chat.Role) genai.Role {
	switch role {
	case chat.RoleUser:
		return genai.RoleUser
	case chat.RoleSystem:
		return genai.RoleModel
	default:
		return genai.RoleUser
	}
}

func (g *Gemini) contentFromMessage(message *chat.Message) *genai.Content {
	parts := []*genai.Part{}
	for _, file := range message.Files {
		b, err := io.ReadAll(file.Data)
		if err != nil {
			continue
		}
		parts = append(parts, genai.NewPartFromBytes(b, file.MIMEType))
	}
	if message.Content != "" {
		parts = append(parts, genai.NewPartFromText(message.Content))
	}
	content := genai.NewContentFromParts(parts, g.role(message.Role))
	return content
}

func (g *Gemini) contentFromKnowledges(knowledges []*knowledge.Knowledge) *genai.Content {
	builder := strings.Builder{}
	builder.WriteString("# 知識\n\n")
	builder.WriteString("以下の知識を参考にしてください。\n\n")
	for _, knowledge := range knowledges {
		builder.WriteString(fmt.Sprintf("## %s\n\n%s", knowledge.Title, knowledge.Content))
	}
	return genai.NewContentFromText(builder.String(), genai.RoleUser)
}
