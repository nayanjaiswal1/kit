package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Config struct {
	Endpoint       string
	AccessKey      string
	SecretKey      string
	UseSSL         bool
	PublicEndpoint string
	PublicUseSSL   bool
	Bucket         string
	PrivateBucket  string
}

type MinioClient struct {
	client         *minio.Client
	publicClient   *minio.Client
	bucket         string
	publicEndpoint string
	publicUseSSL   bool
}

func NewMinioClient(cfg Config) (*MinioClient, error) {
	creds := credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  creds,
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: minio init: %w", err)
	}

	publicClient, err := minio.New(cfg.PublicEndpoint, &minio.Options{
		Creds:  creds,
		Secure: cfg.PublicUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: minio public client init: %w", err)
	}

	return &MinioClient{
		client:         client,
		publicClient:   publicClient,
		bucket:         cfg.Bucket,
		publicEndpoint: cfg.PublicEndpoint,
		publicUseSSL:   cfg.PublicUseSSL,
	}, nil
}

func (m *MinioClient) EnsureBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return fmt.Errorf("storage: check bucket %q: %w", m.bucket, err)
	}
	if exists {
		return nil
	}
	if err := m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("storage: create bucket %q: %w", m.bucket, err)
	}
	policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + m.bucket + `/*"]}]}`
	if err := m.client.SetBucketPolicy(ctx, m.bucket, policy); err != nil {
		return fmt.Errorf("storage: set bucket policy: %w", err)
	}
	return nil
}

func (m *MinioClient) Upload(ctx context.Context, key, contentType string, r io.Reader, size int64) (string, error) {
	_, err := m.client.PutObject(ctx, m.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("storage: upload %q: %w", key, err)
	}
	scheme := "http"
	if m.publicUseSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, m.publicEndpoint, m.bucket, key), nil
}

func (m *MinioClient) Download(ctx context.Context, key string) ([]byte, error) {
	obj, err := m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("storage: download %q: %w", key, err)
	}
	defer obj.Close()
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("storage: read %q: %w", key, readErr(err))
	}
	return data, nil
}

func (m *MinioClient) Delete(ctx context.Context, key string) error {
	err := m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("storage: delete %q: %w", key, err)
	}
	return nil
}

const presignedPostTTL = 30 * time.Minute

func (m *MinioClient) PresignedPost(ctx context.Context, key, mimeType string, maxBytes int64) (string, map[string]string, error) {
	policy := minio.NewPostPolicy()
	if err := errors.Join(
		policy.SetBucket(m.bucket),
		policy.SetKey(key),
		policy.SetExpires(time.Now().UTC().Add(presignedPostTTL)),
		policy.SetContentType(mimeType),
		policy.SetContentLengthRange(1, maxBytes),
	); err != nil {
		return "", nil, fmt.Errorf("storage: post policy %q: %w", key, err)
	}
	u, fields, err := m.publicClient.PresignedPostPolicy(ctx, policy)
	if err != nil {
		return "", nil, fmt.Errorf("storage: presigned post %q: %w", key, err)
	}
	return u.String(), fields, nil
}

func (m *MinioClient) PresignedGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	u, err := m.publicClient.PresignedGetObject(ctx, m.bucket, key, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("storage: presigned get %q: %w", key, err)
	}
	return u.String(), nil
}

type PrivateMinioClient struct {
	client *minio.Client
	bucket string
}

func NewPrivateMinioClient(cfg Config) (*PrivateMinioClient, error) {
	creds := credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  creds,
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: private minio init: %w", err)
	}
	return &PrivateMinioClient{client: client, bucket: cfg.PrivateBucket}, nil
}

func (m *PrivateMinioClient) EnsureBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return fmt.Errorf("storage: check private bucket %q: %w", m.bucket, err)
	}
	if exists {
		return nil
	}
	if err := m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("storage: create private bucket %q: %w", m.bucket, err)
	}
	return nil
}

func (m *PrivateMinioClient) Upload(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	if _, err := m.client.PutObject(ctx, m.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	}); err != nil {
		return fmt.Errorf("storage: private upload %q: %w", key, err)
	}
	return nil
}

func (m *PrivateMinioClient) Download(ctx context.Context, key string) ([]byte, error) {
	obj, err := m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("storage: private download %q: %w", key, err)
	}
	defer obj.Close()
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("storage: private read %q: %w", key, readErr(err))
	}
	return data, nil
}

func (m *PrivateMinioClient) Delete(ctx context.Context, key string) error {
	if err := m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("storage: private delete %q: %w", key, err)
	}
	return nil
}

func (m *PrivateMinioClient) List(ctx context.Context, prefix string) ([]PrivateObject, error) {
	var out []PrivateObject
	for obj := range m.client.ListObjects(ctx, m.bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if obj.Err != nil {
			return nil, fmt.Errorf("storage: private list %q: %w", prefix, obj.Err)
		}
		out = append(out, PrivateObject{Key: obj.Key, LastModified: obj.LastModified})
	}
	return out, nil
}

func readErr(err error) error {
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return ErrObjectNotFound
	}
	return err
}
