package domain

import (
	"context"

	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/domain/knowledge"
)

type Request struct {
	SessionID  string
	Memory     []*chat.Message
	Knowledges []*knowledge.Knowledge
	Content    string
	Files      []*chat.File
}

type Response struct {
	Messages []*chat.Message
}

type LLM interface {
	Request(ctx context.Context, request Request) (*Response, error)
}
