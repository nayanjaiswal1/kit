package storage

import (
	"errors"
	"testing"

	"github.com/minio/minio-go/v7"
)

func TestReadErrTellsMissingObjectFromOutage(t *testing.T) {
	if !errors.Is(readErr(minio.ErrorResponse{Code: "NoSuchKey"}), ErrObjectNotFound) {
		t.Fatal("a missing key must map to ErrObjectNotFound")
	}
	if errors.Is(readErr(minio.ErrorResponse{Code: "SlowDown"}), ErrObjectNotFound) {
		t.Fatal("an outage must not look like a missing key")
	}
}
