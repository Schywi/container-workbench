package minio

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// need docker-compose running
func TestMinioClient_UploadObjectIntegration(t *testing.T) {
	t.Skip("requires a local MinIO instance")
	ctx := context.Background()
	endpoint := "localhost:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false

	t.Run("Given: A Minio client and test data", func(t *testing.T) {
		client, err := NewClient(endpoint, endpoint, accessKeyID, secretAccessKey, useSSL)
		require.NoError(t, err, "failed to create client")

		content := []byte("Integration test file content")
		reader := bytes.NewReader(content)
		bucket := BucketSessions
		prefix := "testuser/testsession"
		objectName := "test_upload.png"
		contentType := "image/png"

		t.Run("When: UploadObject is called", func(t *testing.T) {
			absURL, err := client.UploadObject(ctx, bucket, prefix, objectName, reader, int64(len(content)), contentType)

			t.Run("Then: It should upload the object successfully and return a URL", func(t *testing.T) {
				require.NoError(t, err, "UploadObject failed")
				assert.NotEmpty(t, absURL, "Uploaded object URL should not be empty")
				t.Logf("Uploaded object available at: %s", absURL)

				// Verify that the object exists by using the underlying minio client.
				key := fmt.Sprintf("%s/%s", prefix, objectName)
				stat, err := client.minioClient.StatObject(ctx, string(bucket), key, minio.StatObjectOptions{})

				t.Run("And: The object should exist in Minio with the correct size", func(t *testing.T) {
					require.NoError(t, err, "failed to stat uploaded object")
					assert.Equal(t, int64(len(content)), stat.Size, "expected object size to match uploaded content size")
				})
			})
		})
	})
}

func TestMinioClient_PresignedURLsIntegration(t *testing.T) {
	t.Skip("requires a local MinIO instance")
	ctx := context.Background()
	endpoint := "localhost:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false
	expiry := 15 * time.Minute

	t.Run("Given: A Minio client", func(t *testing.T) {
		client, err := NewClient(endpoint, endpoint, accessKeyID, secretAccessKey, useSSL)
		require.NoError(t, err, "failed to create client")

		t.Run("When: GetPresignedPutURL is called for the generated bucket", func(t *testing.T) {
			bucket := BucketArtifacts
			prefix := "testuser/testsession"
			objectName := "test_audio.mp3"
			putURLStr, err := client.GetPresignedPutURL(ctx, bucket, fmt.Sprintf("%s/%s", prefix, objectName), expiry)

			t.Run("Then: It should return a valid presigned PUT URL", func(t *testing.T) {
				require.NoError(t, err, "GetPresignedPutURL failed")
				_, err := url.Parse(putURLStr)
				assert.NoError(t, err, "invalid presigned PUT URL")
				t.Logf("Presigned PUT URL: %s", putURLStr)
			})
		})

		t.Run("Given: A Minio client and an uploaded object in the drawings bucket", func(t *testing.T) {
			testContent := []byte("Test content for presigned GET URL")
			reader := bytes.NewReader(testContent)
			uploadPrefix := "testuser/testsession"
			uploadObjectName := "test_get.png"
			contentType := "image/png"

			_, err = client.UploadObject(ctx, BucketSessions, uploadPrefix, uploadObjectName, reader, int64(len(testContent)), contentType)
			require.NoError(t, err, "UploadObject failed during setup")

			t.Run("When: GetPresignedGetURL is called for the uploaded object", func(t *testing.T) {
				getURLStr, err := client.GetPresignedGetURL(ctx, BucketSessions, uploadPrefix, uploadObjectName, expiry)

				t.Run("Then: It should return a valid presigned GET URL", func(t *testing.T) {
					require.NoError(t, err, "GetPresignedGetURL failed")
					_, err := url.Parse(getURLStr)
					assert.NoError(t, err, "invalid presigned GET URL")
					t.Logf("Presigned GET URL: %s", getURLStr)
				})
			})
		})
	})
}
