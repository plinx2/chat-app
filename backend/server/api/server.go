package api

import (
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	handlerKnowledge *HandlerKnowledge
	handlerChat      *HandlerChat
}

func NewServer(
	handlerKnowledge *HandlerKnowledge,
	handlerChat *HandlerChat,
) *Server {
	return &Server{
		handlerKnowledge: handlerKnowledge,
		handlerChat:      handlerChat,
	}
}

type Options struct {
	Port int `help:"Port to listen on" short:"p" default:"8080" env:"PORT"`
}

func (s *Server) Run() {
	cli := humacli.New(func(h humacli.Hooks, o *Options) {
		_, router := s.api()
		h.OnStart(func() {
			http.ListenAndServe(fmt.Sprintf(":%d", o.Port), router)
		})
	})
	cli.Run()
}

func (s *Server) OpenAPI() *huma.OpenAPI {
	api, _ := s.api()
	return api.OpenAPI()
}

func (s *Server) api() (huma.API, *chi.Mux) {
	router := chi.NewMux()
	api := humachi.New(router, huma.DefaultConfig("Chat API", "1.0.0"))

	// Knowledge endpoints
	s.handlerKnowledge.ListKnowledge(api, "/api/knowledge")
	s.handlerKnowledge.CreateKnowledge(api, "/api/knowledge")
	s.handlerKnowledge.UpdateKnowledge(api, "/api/knowledge")
	s.handlerKnowledge.GetKnowledge(api, "/api/knowledge")
	s.handlerKnowledge.DeleteKnowledge(api, "/api/knowledge")

	// Chat endpoints
	s.handlerChat.ListSessions(api, "/api/chat")
	s.handlerChat.CreateSession(api, "/api/chat")
	s.handlerChat.GetSession(api, "/api/chat")
	s.handlerChat.DeleteSession(api, "/api/chat")
	s.handlerChat.ListMessages(api, "/api/chat")
	s.handlerChat.SendMessage(api, "/api/chat")

	return api, router
}
