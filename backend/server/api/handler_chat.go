package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plinx2/chat-app/domain"
	"github.com/plinx2/chat-app/domain/chat"
)

type HandlerChat struct {
	assistant *domain.AIAssistant
	chatRepo  chat.Repository
}

func NewHandlerChat(assistant *domain.AIAssistant, chatRepo chat.Repository) *HandlerChat {
	return &HandlerChat{
		assistant: assistant,
		chatRepo:  chatRepo,
	}
}

// ListSessions

type ListSessionsRequest struct {
	Limit int `query:"limit" default:"10"`
	Page  int `query:"page" default:"1"`
}

type ListSessionsResponse struct {
	Body struct {
		Items []Session `json:"items" nullable:"false"`
		Total int       `json:"total"`
	}
}

func (h *HandlerChat) ListSessions(api huma.API, prefix string) {
	huma.Get(
		api,
		prefix+"/sessions",
		func(ctx context.Context, req *ListSessionsRequest) (*ListSessionsResponse, error) {
			options := chat.ListSessionsOptions{
				Limit: req.Limit,
				Page:  req.Page,
			}

			sessions, err := h.chatRepo.ListSessions(ctx, options)
			if err != nil {
				return nil, err
			}
			total, err := h.chatRepo.CountSessions(ctx, options)
			if err != nil {
				return nil, err
			}

			items := make([]Session, len(sessions))
			for i, session := range sessions {
				items[i] = Session{}.FromEntity(session)
			}

			return &ListSessionsResponse{
				Body: struct {
					Items []Session `json:"items" nullable:"false"`
					Total int       `json:"total"`
				}{
					Items: items,
					Total: total,
				},
			}, nil
		},
		func(o *huma.Operation) {
			o.Description = "List sessions"
			o.Tags = []string{"chat", "session"}
		},
	)
}

// CreateSession

type CreateSessionRequest struct {
	Body struct {
		Query string  `json:"query" minLength:"1"`
		Files []*File `json:"files,omitempty"`
	}
}

type CreateSessionResponse struct {
	Body struct {
		Session  Session   `json:"session"`
		Messages []Message `json:"messages" nullable:"false"`
	}
}

func (h *HandlerChat) CreateSession(api huma.API, prefix string) {
	huma.Post(
		api,
		prefix+"/sessions",
		func(ctx context.Context, req *CreateSessionRequest) (*CreateSessionResponse, error) {
			files := make([]*chat.File, len(req.Body.Files))
			for i, file := range req.Body.Files {
				files[i] = &chat.File{
					Name:     file.Name,
					MIMEType: file.MIMEType,
					Loc:      file.Loc,
				}
			}
			session, messages, err := h.assistant.StartSession(ctx, req.Body.Query, files)
			if err != nil {
				return nil, err
			}
			items := make([]Message, len(messages))
			for i, message := range messages {
				items[i] = Message{}.FromEntity(message)
			}
			return &CreateSessionResponse{
				Body: struct {
					Session  Session   `json:"session"`
					Messages []Message `json:"messages" nullable:"false"`
				}{
					Session:  Session{}.FromEntity(session),
					Messages: items,
				},
			}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Create a new session"
			o.Tags = []string{"chat", "session"}
		},
	)
}

// GetSession

type GetSessionRequest struct {
	ID string `path:"id"`
}

type GetSessionResponse struct {
	Body struct {
		Session Session `json:"session"`
	}
}

func (h *HandlerChat) GetSession(api huma.API, prefix string) {
	huma.Get(
		api,
		prefix+"/sessions/{id}",
		func(ctx context.Context, req *GetSessionRequest) (*GetSessionResponse, error) {
			sessions, err := h.chatRepo.ListSessions(ctx, chat.ListSessionsOptions{
				IDs:   []string{req.ID},
				Limit: 1,
			})
			if err != nil {
				return nil, err
			}
			if len(sessions) == 0 {
				return nil, huma.Error404NotFound("session not found")
			}
			return &GetSessionResponse{Body: struct {
				Session Session `json:"session"`
			}{Session: Session{}.FromEntity(sessions[0])}}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Get a session"
			o.Tags = []string{"chat", "session"}
		},
	)
}

// DeleteSession

type DeleteSessionRequest struct {
	ID string `path:"id"`
}

type DeleteSessionResponse struct{}

func (h *HandlerChat) DeleteSession(api huma.API, prefix string) {
	huma.Delete(
		api,
		prefix+"/sessions/{id}",
		func(ctx context.Context, req *DeleteSessionRequest) (*DeleteSessionResponse, error) {
			if err := h.chatRepo.DeleteSession(ctx, req.ID); err != nil {
				return nil, err
			}
			return &DeleteSessionResponse{}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Delete a session"
			o.Tags = []string{"chat", "session"}
		},
	)
}

// ListMessages

type ListMessagesRequest struct {
	SessionID string `path:"id"`
	Limit     int    `query:"limit" default:"100"`
	Page      int    `query:"page" default:"1"`
}

type ListMessagesResponse struct {
	Body struct {
		Items []Message `json:"items" nullable:"false"`
		Total int       `json:"total"`
	}
}

func (h *HandlerChat) ListMessages(api huma.API, prefix string) {
	huma.Get(
		api,
		prefix+"/sessions/{id}/messages",
		func(ctx context.Context, req *ListMessagesRequest) (*ListMessagesResponse, error) {
			options := chat.ListMessagesOptions{
				SessionIDs: []string{req.SessionID},
				Limit:      req.Limit,
				Page:       req.Page,
			}

			messages, err := h.chatRepo.ListMessages(ctx, options)
			if err != nil {
				return nil, err
			}
			total, err := h.chatRepo.CountMessages(ctx, options)
			if err != nil {
				return nil, err
			}

			items := make([]Message, len(messages))
			for i, message := range messages {
				items[i] = Message{}.FromEntity(message)
			}

			return &ListMessagesResponse{
				Body: struct {
					Items []Message `json:"items" nullable:"false"`
					Total int       `json:"total"`
				}{
					Items: items,
					Total: total,
				},
			}, nil
		},
		func(o *huma.Operation) {
			o.Description = "List messages for a session"
			o.Tags = []string{"chat", "message"}
		},
	)
}

// SendMessage

type SendMessageRequest struct {
	SessionID string `path:"id"`
	Body      struct {
		Content string `json:"content" minLength:"1"`
		Files   []File `json:"files,omitempty"`
	}
}

type SendMessageResponse struct {
	Body struct {
		Session  Session   `json:"session"`
		Messages []Message `json:"messages" nullable:"false"`
	}
}

func (h *HandlerChat) SendMessage(api huma.API, prefix string) {
	huma.Post(
		api,
		prefix+"/sessions/{id}/messages",
		func(ctx context.Context, req *SendMessageRequest) (*SendMessageResponse, error) {
			files := make([]*chat.File, len(req.Body.Files))
			for i, file := range req.Body.Files {
				files[i] = file.ToEntity()
			}
			session, messages, err := h.assistant.SendMessage(ctx, req.SessionID, req.Body.Content, files)
			if err != nil {
				return nil, err
			}
			items := make([]Message, len(messages))
			for i, message := range messages {
				items[i] = Message{}.FromEntity(message)
			}
			return &SendMessageResponse{
				Body: struct {
					Session  Session   `json:"session"`
					Messages []Message `json:"messages" nullable:"false"`
				}{
					Session:  Session{}.FromEntity(session),
					Messages: items,
				},
			}, nil
		},
		func(o *huma.Operation) {
			o.Description = "Send a message to the llm"
			o.Tags = []string{"chat", "message"}
		},
	)
}
