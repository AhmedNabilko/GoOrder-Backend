package storage

import (
	"context"
	"io"
)

// StorageBackend is a generic interface for object storage backends.
// It is implemented by BunnyService, S3Service, and any other storage provider.
type StorageBackend interface {
	UploadFile(ctx context.Context, key string, body io.Reader, contentType string) (string, error)
	DeleteFile(ctx context.Context, key string) error
}
