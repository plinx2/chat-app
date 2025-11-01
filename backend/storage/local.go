package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/plinx2/chat-app/domain/chat"
)

type StorageLocal struct {
	base string
}

func NewStorageLocal(base string) (*StorageLocal, error) {
	if err := os.MkdirAll(base, 0755); err != nil {
		return nil, err
	}
	return &StorageLocal{
		base: base,
	}, nil
}

func (s *StorageLocal) UploadFile(ctx context.Context, file *chat.File) (*chat.File, error) {
	filePath := filepath.Join(s.base, file.Loc)
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return nil, err
	}

	b, err := io.ReadAll(file.Data)
	if err != nil {
		return nil, err
	}

	mimeType := http.DetectContentType(b)
	file.MIMEType = mimeType

	if err := os.WriteFile(filePath, b, 0644); err != nil {
		return nil, err
	}

	file.Data = bytes.NewReader(b)
	return file, nil
}

func (s *StorageLocal) DownloadFile(ctx context.Context, file *chat.File) (*chat.File, error) {
	filePath := filepath.Join(s.base, file.Loc)
	b, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	file.Data = bytes.NewReader(b)
	return file, nil
}
