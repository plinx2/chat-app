package chat

import "context"

type Storage interface {
	UploadFile(ctx context.Context, file *File) (*File, error)
	DownloadFile(ctx context.Context, file *File) (*File, error)
}
