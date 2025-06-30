 
package minio

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"log"

	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/cors"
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
 
// ensureBucket creates bucket if it doesn't exist and sets up CORS
func (c *Client) ensureBucket(ctx context.Context, bucketName BucketName) error {
    if err := c.createBucketIfNotExists(ctx, bucketName); err != nil {
        return err
    }
    return c.setupCORSIfNeeded(ctx, bucketName)
}

// createBucketIfNotExists checks and creates bucket if needed
func (c *Client) createBucketIfNotExists(ctx context.Context, bucketName BucketName) error {
    exists, err := c.minioClient.BucketExists(ctx, string(bucketName))
    if err != nil {
        return fmt.Errorf("failed to check bucket '%s': %w", bucketName, err)
    }
    
    if exists {
        log.Printf("Bucket '%s' already exists", bucketName)
        return nil
    }
    
    err = c.minioClient.MakeBucket(ctx, string(bucketName), minio.MakeBucketOptions{})
    if err != nil {
        return fmt.Errorf("failed to create bucket '%s': %w", bucketName, err)
    }
    
    log.Printf("Bucket '%s' created successfully", bucketName)
    return nil
}

// setupCORSIfNeeded applies default CORS if not configured
func (c *Client) setupCORSIfNeeded(ctx context.Context, bucketName BucketName) error {
    _, err := c.minioClient.GetBucketCors(ctx, string(bucketName))
    if err == nil {
        log.Printf("CORS already configured for bucket '%s'", bucketName)
        return nil
    }
    
    if !c.isMissingCORSError(err) {
        return fmt.Errorf("failed to check CORS for bucket '%s': %w", bucketName, err)
    }
    
    return c.applyCORS(ctx, bucketName)
}

// isMissingCORSError checks if error indicates missing CORS config
func (c *Client) isMissingCORSError(err error) bool {
    minioErr, ok := err.(minio.ErrorResponse)
    return ok && minioErr.Code == "NoSuchCORSConfiguration"
}

// applyCORS sets default CORS configuration
func (c *Client) applyCORS(ctx context.Context, bucketName BucketName) error {
    config := c.defaultCORSConfig()
    err := c.minioClient.SetBucketCors(ctx, string(bucketName), config)
    if err != nil {
        return fmt.Errorf("failed to set CORS for bucket '%s': %w", bucketName, err)
    }
    
    log.Printf("Default CORS applied to bucket '%s'", bucketName)
    return nil
}

// defaultCORSConfig returns standard CORS configuration
func (c *Client) defaultCORSConfig() *cors.Config {
    rule := cors.Rule{
        AllowedOrigin: []string{"*"},
        AllowedMethod: []string{"GET", "PUT", "POST", "DELETE"},
        AllowedHeader: []string{"*"},
        ExposeHeader:  []string{"ETag"},
        MaxAgeSeconds: 3000,
    }
    return cors.NewConfig([]cors.Rule{rule})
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


// GetObject retrieves an object from the specified bucket using its full key.
// It returns an io.ReadCloser which must be closed by the caller.
func (c *Client) GetObject(ctx context.Context, bucket BucketName, key string) (io.ReadCloser, error) {
	// No need to ensure bucket exists for getting, it would just fail if not found.

	object, err := c.minioClient.GetObject(ctx, string(bucket), key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object '%s' from bucket '%s': %w", key, string(bucket), err)
	}

	// It's crucial for the caller to close this object when done.
	return object, nil
}


// GetPresignedPutURL generates a presigned URL for uploading an object.
// prefix is the path, objectName is the file name
// the path is : bucket/prefix/objectname
/*
func (c *Client) GetPresignedPutURL(ctx context.Context, bucket BucketName, prefix, objectName string, expiry time.Duration) (string, error) {
 
	if err := c.ensureBucket(ctx, bucket); err != nil {
		return "", err
	}

	key := constructKey(prefix, objectName)
	//presignOptions := make(url.Values)
	//presignOptions.Set("host", c.exEndpoint)

	// Generate the presigned URL using the internal client, but with options for the external host
	putURL, err := c.minioClient.PresignedPutObject(
		ctx,
		string(bucket),
		key,
		expiry,
		//presignOptions,  
	)

	if err != nil {
		return "", fmt.Errorf("failed to get presigned PUT URL: %w", err)
	}
	return putURL.String(), nil
}

*/

// GetPresignedPutURL generates a presigned URL for PUT operations
// Uses the same key structure and bucket handling as GetObject
func (c *Client) GetPresignedPutURL(ctx context.Context, bucket BucketName, key string, expiry time.Duration) (string, error) {
	log.Printf("MinioClient: GetPresignedPutURL called for bucket: %s, key: %s", bucket, key)

	// Ensure bucket exists (similar to how GetObject would fail if bucket doesn't exist)
	if err := c.ensureBucket(ctx, bucket); err != nil {
		log.Printf("MinioClient: Error ensuring bucket '%s' exists: %v", bucket, err)
		return "", fmt.Errorf("failed to ensure bucket exists: %w", err)
	}

	// Generate presigned PUT URL using the same key structure
	putURL, err := c.minioClient.PresignedPutObject(
		ctx,
		string(bucket),
		key,
		expiry,
		 
	)
	if err != nil {
		return "", fmt.Errorf("failed to get presigned PUT URL for key '%s' in bucket '%s': %w", key, string(bucket), err)
	}

	log.Printf("MinioClient: Successfully generated presigned PUT URL for key: %s", key)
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
