package minio

// BucketName defines a type for bucket names.
type BucketName string

// Default bucket names used for the application.
const (
	BucketSessions  BucketName = "sessions"
	BucketArtifacts BucketName = "artifacts"
)
