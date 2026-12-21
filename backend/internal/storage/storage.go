package storage

import (
	"context"
	"errors"
	"io"
)

var (
	ErrStorageUnavailable = errors.New("object storage unavailable")
	ErrObjectNotFound     = errors.New("object not found")
)

type Storage interface {
	Put(ctx context.Context, objectKey, contentType string, content []byte) error
	Get(ctx context.Context, objectKey string) (io.ReadCloser, error)
	Delete(ctx context.Context, objectKey string) error
}
