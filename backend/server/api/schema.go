package api

import (
	"time"

	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/domain/knowledge"
)

type Knowledge struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Knowledge) FromEntity(entity *knowledge.Knowledge) Knowledge {
	return Knowledge{
		ID:        entity.ID,
		Title:     entity.Title,
		Content:   entity.Content,
		Tags:      entity.Tags,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

func (k Knowledge) ToEntity() *knowledge.Knowledge {
	return &knowledge.Knowledge{
		ID:        k.ID,
		Title:     k.Title,
		Content:   k.Content,
		Tags:      k.Tags,
		CreatedAt: k.CreatedAt,
		UpdatedAt: k.UpdatedAt,
	}
}

type Session struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Session) FromEntity(entity *chat.Session) Session {
	return Session{
		ID:        entity.ID,
		Title:     entity.Title,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

type Message struct {
	ID        string    `json:"id"`
	SessionID string    `json:"sessionId"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Files     []File    `json:"files"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Message) FromEntity(entity *chat.Message) Message {
	files := make([]File, len(entity.Files))
	for i, file := range entity.Files {
		files[i] = File{}.FromEntity(file)
	}
	return Message{
		ID:        entity.ID,
		SessionID: entity.SessionID,
		Role:      string(entity.Role),
		Content:   entity.Content,
		Files:     files,
	}
}

type File struct {
	Name     string `json:"name"`
	MIMEType string `json:"mimeType"`
	Loc      string `json:"loc"`
}

func (File) FromEntity(entity *chat.File) File {
	return File{
		Name:     entity.Name,
		MIMEType: entity.MIMEType,
		Loc:      entity.Loc,
	}
}

func (f File) ToEntity() *chat.File {
	return &chat.File{
		Name:     f.Name,
		MIMEType: f.MIMEType,
		Loc:      f.Loc,
	}
}
