 
package minio

import (
	"context"
	"fmt"
	"io"
	"net/url"

	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client wraps the minio.Client and implements the Storage interface.
type Client struct {
	minioClient *minio.Client
	inEndpoint    string // Base URL for accessing objects (e.g., http://localhost:9000)
	exEndpoint    string
}

// NewClient creates a new instance of the MinIO client.
// endpoint: URL of the MinIO server (e.g., "localhost:9000")
// accessKeyID, secretAccessKey: credentials for MinIO access
// useSSL: whether to use SSL
func NewClient(inEndpoint,exEndpoint, accessKeyID, secretAccessKey string, useSSL bool) (*Client, error) {
	mClient, err := minio.New(inEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize minio client: %w", err)
	}
	return &Client{
		minioClient: mClient,
		inEndpoint: fmt.Sprintf("http://%s", inEndpoint),
		exEndpoint: fmt.Sprintf("http://%s", exEndpoint),
	}, nil
}

// ensureBucket checks if a bucket exists and creates it if it does not.
func (c *Client) ensureBucket(ctx context.Context, bucketName BucketName) error {
	exists, err := c.minioClient.BucketExists(ctx, string(bucketName))
	if err != nil {
		return fmt.Errorf("bucket exists check failed: %w", err)
	}
	if !exists {
		if err = c.minioClient.MakeBucket(ctx, string(bucketName), minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("failed to create bucket %s: %w", bucketName, err)
		}
	}
	return nil
}

// constructKey constructs an object key using the prefix and object name.
func constructKey(prefix, objectName string) string {
	if prefix != "" {
		return fmt.Sprintf("%s/%s", prefix, objectName)
	}
	return objectName
}

// UploadObject uploads an object to the specified bucket using a key built from the given prefix and objectName.
func (c *Client) UploadObject(ctx context.Context, bucket BucketName, prefix, objectName string, reader io.Reader, objectSize int64, contentType string) (string, error) {
	// Ensure the bucket exists.
	if err := c.ensureBucket(ctx, bucket); err != nil {
		return "", err
	}

	key := constructKey(prefix, objectName)
	

	// Upload the object.
	_, err := c.minioClient.PutObject(
		ctx, 
		string(bucket), 
		key, 
		reader, 
		objectSize, minio.PutObjectOptions{ContentType: contentType})
	
	if err != nil {
		return "", fmt.Errorf("failed to upload object: %w", err)
	}
 
	return key, nil
}

// GetPresignedPutURL generates a presigned URL for uploading an object.
// prefix is the path, objectName is the file name
// the path is : bucket/prefix/objectname
func (c *Client) GetPresignedPutURL(ctx context.Context, bucket BucketName, prefix, objectName string, expiry time.Duration) (string, error) {
 
	if err := c.ensureBucket(ctx, bucket); err != nil {
		return "", err
	}

	key := constructKey(prefix, objectName)
	presignOptions := make(url.Values)
	presignOptions.Set("host", c.exEndpoint)

	// Generate the presigned URL using the internal client, but with options for the external host
	putURL, err := c.minioClient.PresignedPutObject(
		ctx,
		string(bucket),
		key,
		expiry,
		presignOptions,  
	)

	if err != nil {
		return "", fmt.Errorf("failed to get presigned PUT URL: %w", err)
	}
	return putURL.String(), nil
}

// GetPresignedGetURL generates a presigned URL for downloading an object.
func (c *Client) GetPresignedGetURL(ctx context.Context, bucket BucketName, prefix, objectName string, expiry time.Duration) (string, error) {
	key := constructKey(prefix, objectName)
	presignOptions := make(url.Values)
	presignOptions.Set("host", c.exEndpoint)
 
	getURL, err := c.minioClient.PresignedGetObject(
		ctx,
		string(bucket),
		key,
		expiry,
		presignOptions,  
	)

	if err != nil {
		return "", fmt.Errorf("failed to get presigned GET URL: %w", err)
	}
	return getURL.String(), nil
}
