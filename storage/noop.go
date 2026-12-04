package storage

import (
	"context"
	"io"
	"time"
)

type NoopClient struct{}

func (n *NoopClient) Upload(_ context.Context, key, _ string, _ io.Reader, _ int64) (string, error) {
	return "https://test-storage/" + key, nil
}

func (n *NoopClient) Download(_ context.Context, _ string) ([]byte, error) {
	return nil, ErrStorageUnavailable
}

func (n *NoopClient) Delete(_ context.Context, _ string) error {
	return nil
}

func (n *NoopClient) PresignedPost(_ context.Context, _, _ string, _ int64) (string, map[string]string, error) {
	return "", nil, ErrStorageUnavailable
}

func (n *NoopClient) PresignedGetURL(_ context.Context, key string, _ time.Duration) (string, error) {
	return "https://test-storage/" + key, nil
}

type NoopPrivateClient struct{}

func (n *NoopPrivateClient) Upload(_ context.Context, _, _ string, _ io.Reader, _ int64) error {
	return ErrStorageUnavailable
}

func (n *NoopPrivateClient) Download(_ context.Context, _ string) ([]byte, error) {
	return nil, ErrStorageUnavailable
}

func (n *NoopPrivateClient) Delete(_ context.Context, _ string) error {
	return nil
}

func (n *NoopPrivateClient) List(_ context.Context, _ string) ([]PrivateObject, error) {
	return nil, nil
}
