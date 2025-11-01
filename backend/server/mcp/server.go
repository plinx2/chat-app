package mcp

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	toolKnowledge *ToolKnowledge
	addr          string
}

func WithAddr(addr string) func(*Server) {
	return func(s *Server) {
		s.addr = addr
	}
}

func NewServer(ctx context.Context, toolKnowledge *ToolKnowledge, opts ...func(*Server)) *Server {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	s := &Server{toolKnowledge: toolKnowledge, addr: addr}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Server) Run(ctx context.Context) error {
	server := mcp.NewServer(&mcp.Implementation{
		Name: "knowledge-provider",
	}, nil)

	toolKnowledge, toolKnowledgeHandler := s.toolKnowledge.Tool()
	mcp.AddTool(server, toolKnowledge, toolKnowledgeHandler)

	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)

	if err := http.ListenAndServe(s.addr, handler); err != nil {
		return err
	}

	return nil
}
