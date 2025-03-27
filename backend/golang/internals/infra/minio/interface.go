
package minio

import (
	"context"
	"io"
	"time"
)

// Storage defines the interface for interacting with the MinIO object storage.
type Storage interface {
	UploadObject(ctx context.Context, bucket, objectName string, reader io.Reader, objectSize int64, contentType string) (string, error)
	GetPresignedPutURL(ctx context.Context, bucket, objectName string, expiry time.Duration) (string, error)
	GetPresignedGetURL(ctx context.Context, bucket, objectName string, expiry time.Duration) (string, error)
}
