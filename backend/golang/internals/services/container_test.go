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

// Setup function
func setupTest(t *testing.T) (*infra.ContainerRepository, *services.ContainerService, context.Context) {
    // Initialize database connection, repo, and service for testing
    db := bun.NewDB(/* database connection details */)
    kn := &knative.KnativeClient{} // Mock Knative client
    repo := infra.NewContainerRepository(db, kn)
    service := services.NewContainerService(repo)
    ctx := context.Background()

    return repo, service, ctx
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


func TestDetachPodFromUser(t *testing.T) {
    repo, service, ctx := setupTest(t)

    t.Run("Given: A container with a completed session", func(t *testing.T) {
        containerID := uuid.New().String()
        userID := int64(1)

        // Simulate a completed session
        err := repo.CreateContainer(ctx, containerID)
        require.NoError(t, err)

        // Simulate that the container's session is marked as completed
        err = repo.BookContainer(ctx, containerID, userID, time.Now(), time.Now().Add(1*time.Hour))
        require.NoError(t, err)
        
        // need to pass the id that was created by BookContainer
        err =  repo.UpdateContainerSessionCompletion(ctx,userID,2)
        require.NoError(t, err)

        t.Run("When: Detach pod from the user", func(t *testing.T) {
            err := service.DetachPodFromUser(ctx, userID, containerID)
            t.Run("Then: The container should be deleted and marked as deleted", func(t *testing.T) {
                assert.NoError(t, err)
                // Will not work since we can't get inactive containers with the function below
                container, err := repo.CheckDeletedContainer(ctx)
                assert.NoError(t, err)
                assert.Equal(t, "deleted", container.Status)
            })
        })
    })

    t.Run("Given: A container with an incomplete session", func(t *testing.T) {
        containerID := uuid.New().String()
        userID := int64(1)

        err := repo.CreateContainer(ctx, containerID)
        require.NoError(t, err)

        err = repo.BookContainer(ctx, containerID, userID, time.Now(), time.Now().Add(1*time.Hour))
        require.NoError(t, err)
        
        
        // ContainerSession table status was not marked as completed, meaning session isn't completed
        t.Run("When: Detach pod from the user", func(t *testing.T) {
            err := service.DetachPodFromUser(ctx, userID, containerID)
            t.Run("Then: An error should be returned indicating session is not yet completed", func(t *testing.T) {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), "session not yet completed")
            })
        })
    })

    // might not be necessary
    t.Run("Given: A container with an invalid container ID", func(t *testing.T) {
        t.Skip()
        containerID := "invalid-container-id"
        userID := int64(1)

        // need to check what the database return when it dows not find anything
        // this will return "session not completed"
        t.Run("When: Detach pod from the user", func(t *testing.T) {
            err := service.DetachPodFromUser(ctx, userID, containerID)
            t.Run("Then: An error should be returned indicating invalid container ID", func(t *testing.T) {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), "error verifying session completion")
            })
        })
    })
 
 // THis should not be here this is a test for infra deleteContainer function
    t.Run("Given: A container where the Knative service fails to delete", func(t *testing.T) {
        t.Skip()
        containerID := uuid.New().String()
        userID := int64(1)

        // Simulate a completed session
        err := repo.CreateContainer(ctx, containerID)
        require.NoError(t, err)

        // Simulate the successful booking of a container
        err = repo.BookContainer(ctx, containerID, userID, time.Now(), time.Now().Add(1*time.Hour))
        require.NoError(t, err)

        // Simulate Knative deletion failure
        repo.kn = &knative.MockKnativeClient{DeleteServiceError: fmt.Errorf("knative delete error")}

        t.Run("When: Detach pod from the user", func(t *testing.T) {
            err := service.DetachPodFromUser(ctx, userID, containerID)
            t.Run("Then: An error should be returned due to the Knative service failure", func(t *testing.T) {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), "error deleting container")
            })
        })
    })
}


 
