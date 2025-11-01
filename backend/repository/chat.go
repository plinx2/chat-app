package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/repository/ent"
	"github.com/plinx2/chat-app/repository/ent/chatmessage"
	"github.com/plinx2/chat-app/repository/ent/chatsession"
)

type RepositoryChat struct {
	client *ent.Client
}

var _ chat.Repository = (*RepositoryChat)(nil)

func NewRepositoryChat(client *ent.Client) *RepositoryChat {
	return &RepositoryChat{client: client}
}

func (r *RepositoryChat) ListSessions(ctx context.Context, options chat.ListSessionsOptions) ([]*chat.Session, error) {
	query := r.querySessions(options)
	if options.Limit > 0 {
		query = query.Limit(options.Limit)
	}
	if options.Page > 0 {
		query = query.Offset((options.Page - 1) * options.Limit)
	}
	query = query.Order(chatsession.ByUpdatedAt(sql.OrderDesc()))
	sessions, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	chatSessions := make([]*chat.Session, len(sessions))
	for i, session := range sessions {
		chatSessions[i] = &chat.Session{
			ID:        session.ID.String(),
			Title:     session.Title,
			CreatedAt: session.CreatedAt,
			UpdatedAt: session.UpdatedAt,
		}
	}
	return chatSessions, nil
}

func (r *RepositoryChat) CountSessions(ctx context.Context, options chat.ListSessionsOptions) (int, error) {
	return r.querySessions(options).Count(ctx)
}

func (r *RepositoryChat) querySessions(options chat.ListSessionsOptions) *ent.ChatSessionQuery {
	query := r.client.ChatSession.Query()
	if len(options.IDs) > 0 {
		ids := make([]uuid.UUID, len(options.IDs))
		for i, id := range options.IDs {
			ids[i] = uuid.MustParse(id)
		}
		query = query.Where(chatsession.IDIn(ids...))
	}
	return query
}

func (r *RepositoryChat) CreateSession(ctx context.Context, session *chat.Session) (*chat.Session, error) {
	if session.ID == "" {
		session.ID = uuid.New().String()
	}
	_, err := r.client.ChatSession.Create().
		SetID(uuid.MustParse(session.ID)).
		SetTitle(session.Title).
		SetCreatedAt(session.CreatedAt).
		SetUpdatedAt(session.UpdatedAt).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (r *RepositoryChat) UpdateSession(ctx context.Context, session *chat.Session) (*chat.Session, error) {
	_, err := r.client.ChatSession.UpdateOneID(uuid.MustParse(session.ID)).
		SetTitle(session.Title).
		SetUpdatedAt(session.UpdatedAt).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (r *RepositoryChat) DeleteSession(ctx context.Context, id string) error {
	return r.client.ChatSession.DeleteOneID(uuid.MustParse(id)).Exec(ctx)
}

func (r *RepositoryChat) ListMessages(ctx context.Context, options chat.ListMessagesOptions) ([]*chat.Message, error) {
	query := r.queryMessages(options)
	if options.Limit > 0 {
		query = query.Limit(options.Limit)
	}
	if options.Page > 0 {
		query = query.Offset((options.Page - 1) * options.Limit)
	}
	query = query.Order(chatmessage.ByCreatedAt(sql.OrderDesc()))
	query = query.WithFiles()
	messages, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	chatMessages := make([]*chat.Message, len(messages))
	for i, message := range messages {
		files := make([]*chat.File, 0)
		for _, file := range message.Edges.Files {
			files = append(files, &chat.File{
				MIMEType: file.MimeType,
				Name:     file.Name,
				Loc:      file.Loc,
			})
		}
		chatMessages[i] = &chat.Message{
			ID:        message.ID.String(),
			SessionID: message.SessionID.String(),
			Role:      chat.Role(message.Role),
			Content:   message.Content,
			Files:     files,
			CreatedAt: message.CreatedAt,
		}
	}
	return chatMessages, nil
}

func (r *RepositoryChat) CountMessages(ctx context.Context, options chat.ListMessagesOptions) (int, error) {
	return r.queryMessages(options).Count(ctx)
}

func (r *RepositoryChat) queryMessages(options chat.ListMessagesOptions) *ent.ChatMessageQuery {
	query := r.client.ChatMessage.Query()
	if len(options.SessionIDs) > 0 {
		ids := make([]uuid.UUID, len(options.SessionIDs))
		for i, id := range options.SessionIDs {
			ids[i] = uuid.MustParse(id)
		}
		query = query.Where(chatmessage.SessionIDIn(ids...))
	}
	return query
}

func (r *RepositoryChat) CreateMessage(ctx context.Context, message *chat.Message) (*chat.Message, error) {
	files := make([]*ent.MessageFile, 0)
	for _, file := range message.Files {
		files = append(files, &ent.MessageFile{
			MessageID: uuid.MustParse(message.ID),
			MimeType:  file.MIMEType,
			Name:      file.Name,
			Loc:       file.Loc,
		})
	}
	_, err := r.client.ChatMessage.Create().AddFiles(files...).
		SetID(uuid.MustParse(message.ID)).
		SetSessionID(uuid.MustParse(message.SessionID)).
		SetRole(chatmessage.Role(message.Role)).
		SetContent(message.Content).
		SetCreatedAt(message.CreatedAt).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return message, nil
}
