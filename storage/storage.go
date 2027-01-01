package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

type StorageClient interface {
	Upload(ctx context.Context, key, contentType string, r io.Reader, size int64) (string, error)

	Download(ctx context.Context, key string) ([]byte, error)

	Delete(ctx context.Context, key string) error

	PresignedPost(ctx context.Context, key, mimeType string, maxBytes int64) (url string, fields map[string]string, err error)

	PresignedGetURL(ctx context.Context, key string, ttl time.Duration) (string, error)
}

var ErrStorageUnavailable = errStorageUnavailable{}

var ErrObjectNotFound = errors.New("storage: object not found")

type errStorageUnavailable struct{}

func (e errStorageUnavailable) Error() string { return "storage: unavailable" }

type PrivateStore interface {
	Upload(ctx context.Context, key, contentType string, r io.Reader, size int64) error

	Download(ctx context.Context, key string) ([]byte, error)

	Delete(ctx context.Context, key string) error

	List(ctx context.Context, prefix string) ([]PrivateObject, error)
}

type PrivateObject struct {
	Key          string
	LastModified time.Time
}
