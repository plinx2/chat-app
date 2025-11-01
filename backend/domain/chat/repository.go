package chat

import "context"

type ListSessionsOptions struct {
	IDs   []string
	Limit int
	Page  int
}

type ListMessagesOptions struct {
	SessionIDs []string
	Limit      int
	Page       int
}

type Repository interface {
	ListSessions(ctx context.Context, options ListSessionsOptions) ([]*Session, error)
	CountSessions(ctx context.Context, options ListSessionsOptions) (int, error)
	CreateSession(ctx context.Context, session *Session) (*Session, error)
	UpdateSession(ctx context.Context, session *Session) (*Session, error)
	DeleteSession(ctx context.Context, id string) error

	ListMessages(ctx context.Context, options ListMessagesOptions) ([]*Message, error)
	CountMessages(ctx context.Context, options ListMessagesOptions) (int, error)
	CreateMessage(ctx context.Context, message *Message) (*Message, error)
}
