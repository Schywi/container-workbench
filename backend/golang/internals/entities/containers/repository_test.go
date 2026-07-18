package containers

import (
	"context"
	"errors"
	"testing"
	"time"

	internaldb "github.com/Schywi/containers-foundation/backend/golang/internals/infra/db"
	knc "github.com/Schywi/containers-foundation/backend/golang/internals/infra/knative"
	"github.com/Schywi/containers-foundation/backend/golang/internals/infra/minio"
	"github.com/stretchr/testify/require"
)

type failingSessionDataValidator struct{}

func (failingSessionDataValidator) Struct(s interface{}) error {
	switch s.(type) {
	case *SessionData:
		return errors.New("session data validation failed")
	default:
		return nil
	}
}

func (failingSessionDataValidator) StructPartial(s interface{}, fields ...string) error {
	return nil
}

func (failingSessionDataValidator) Var(field interface{}, tag string) error {
	return nil
}

type noopKnativeClient struct{}

func (noopKnativeClient) GenerateKnativeServiceName(prefix knc.PrefixName) (string, error) {
	return "container-a", nil
}

func (noopKnativeClient) IsValidPrefix(name string) bool {
	return true
}

func (noopKnativeClient) CreateService(ctx context.Context, name string) (string, error) {
	return "https://container-a.example.test", nil
}

func (noopKnativeClient) DeleteService(ctx context.Context, name string) error {
	return nil
}

type noopObjectStore struct{}

func (noopObjectStore) GetPresignedPutURL(ctx context.Context, bucket minio.BucketName, key string, expiry time.Duration) (string, error) {
	return "https://upload.example.test", nil
}

func TestBookContainerRollsBackOnSessionDataValidationFailure(t *testing.T) {
	ctx := context.Background()

	db, err := internaldb.NewSQLiteDB("file::memory:?cache=shared", false)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	require.NoError(t, internaldb.RegisterModels(ctx, db,
		(*Availability)(nil),
		(*Session)(nil),
		(*SessionData)(nil),
	))

	_, err = db.NewInsert().Model(&Availability{
		ServiceURL:  "https://container-a.example.test",
		Status:      StatusAvailable,
		ContainerID: "container-a",
	}).Exec(ctx)
	require.NoError(t, err)

	repo := NewRepository(db, noopKnativeClient{}, failingSessionDataValidator{}, noopObjectStore{})

	start := time.Date(2026, 7, 18, 9, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)

	_, err = repo.BookContainer(ctx, "container-a", "session-1", start, end)
	require.Error(t, err)
	require.ErrorContains(t, err, "session data validation failed")

	var availability Availability
	err = db.NewSelect().Model(&availability).Where("container_id = ?", "container-a").Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, StatusAvailable, availability.Status)

	sessions, err := db.NewSelect().Model((*Session)(nil)).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, sessions)

	sessionDataRows, err := db.NewSelect().Model((*SessionData)(nil)).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, sessionDataRows)
}
