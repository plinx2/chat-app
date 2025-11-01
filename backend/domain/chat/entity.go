package chat

import (
	"io"
	"time"
)

type Role string

const (
	RoleUser   Role = "user"
	RoleSystem Role = "system"
)

type Session struct {
	ID        string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Message struct {
	ID        string
	SessionID string
	Role      Role
	Content   string
	Files     []*File
	CreatedAt time.Time
}

type File struct {
	MIMEType string
	Name     string
	Loc      string
	Data     io.Reader
}
