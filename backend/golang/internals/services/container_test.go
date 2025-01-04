package services

import (
	"context"
	"testing"
	"time"


	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrace/bun"

	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

func setupTestDB(t *testing.T) (*bun.DB, *infra.ContainerRepository, *ContainerService) {
	db :=  infra.SetupSQLite()
	ctx := context.Background()

	// Create tables , drop tables if exist
	err := db.ResetModel(ctx, 
		(*models.ContainerSessions)(nil), 
		(*models.ContainerAvailability)(nil),
	)
  
    require.NoError(t, err)
    repo := infra.NewContainerRepository(db)
    containerService := NewContainerService(repo)
    return db, repo, containerService
}


func TestStartSessionIntegration(t *testing.T) {
    db, repo, containerService := setupTestDB(t)
    defer db.Close()

    t.Run("Given: A container created and available in the database", func(t *testing.T) {
        container := &models.ContainerAvailability{ID: 1, Status: "available"}
        _, err := db.NewInsert().Model(container).Exec(context.Background())
        require.NoError(t, err)

        userID := int64(1)
        duration := 20 * time.Minute

        t.Run("When: Starting a session", func(t *testing.T) {
            containerID, err := containerService.StartSession(context.Background(), userID, duration)

            t.Run("Then: The session should start successfully", func(t *testing.T) {
                assert.NoError(t, err)
                assert.Equal(t, int64(1), containerID)
            })

            t.Run("And: The container status should now be 'scheduled'", func(t *testing.T) {
                bookedContainer, err := repo.CheckAvailableContainer(context.Background())
                assert.NoError(t, err)
                assert.Equal(t, "scheduled", bookedContainer.Status)
            })
        })
    })
}

func TestStartSessionWithOverlapIntegration(t *testing.T) {
    db, _, containerService := setupTestDB(t)
    defer db.Close()

    t.Run("Given: A container created and available in the database", func(t *testing.T) {
        container := &models.ContainerAvailability{ID: 1, Status: "available"}
        _, err := db.NewInsert().Model(container).Exec(context.Background())
        require.NoError(t, err)

        userID := int64(1)
        duration := 20 * time.Minute

        t.Run("And: Starting a session for the first time", func(t *testing.T) {
            _, err = containerService.StartSession(context.Background(), userID, duration)
            assert.NoError(t, err)

            t.Run("When: Attempting to start another session that overlaps with the same user ID", func(t *testing.T) {
                _, err = containerService.StartSession(context.Background(), userID, duration)

                t.Run("Then: An error should occur due to overlap with the same user ID", func(t *testing.T) {
                    assert.Error(t, err)
                    assert.Equal(t, "container is already booked for this time interval", err.Error())
                })
            })
			t.Run("When: Attempting to start another session that overlaps with a different user ID", func(t *testing.T) {
				differentUserID := int64(2) // Different user ID
				_, err = containerService.StartSession(context.Background(), differentUserID, duration)
	
				t.Run("Then: An error should occur due to overlap with a different user ID", func(t *testing.T) {
					assert.Error(t, err)
					assert.Equal(t, "container is already booked for this time interval", err.Error())
				})
			})
        })
    })
}


 