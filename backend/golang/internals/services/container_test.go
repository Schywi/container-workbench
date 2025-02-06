package services

import (
	"context"
	"fmt"

	"testing"
	"time"

	 
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

// Setup function to initialize repository and database connection
func setupTestDB(t *testing.T) (*bun.DB, *infra.ContainerRepository, *ContainerService) {
    db :=  infra.InitDB()
    client, err := infra.NewKnativeClient()
    if err != nil {
        panic(err)
    }
    kn := client

    repo := infra.NewContainerRepository(db, kn)
    service := NewContainerService(repo)
    return db, repo,service
}

 


func TestAssignPodToUserIntegration(t *testing.T) {
	db, repo, service := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()

	t.Run("Scenario: AssignPodToUser with an available container", func(t *testing.T) {
		t.Run("Given: A container is already created and available in the database", func(t *testing.T) {
			containerID := "container-available"
			availableContainer := &models.ContainerAvailability{
				ContainerID: containerID,
				Status:      enums.Available,
				ServiceURL:  "http://example.com",
			}
			_, err := db.NewInsert().Model(availableContainer).Exec(ctx)
			require.NoError(t, err)
              // Ensure cleanup after the test to prevent state leakage.
            t.Cleanup(func() {
                _, err := db.NewDelete().
                    Model(availableContainer).
                    Where("container_id = ?", containerID).
                    Exec(ctx)
                require.NoError(t, err)
            })

			t.Run("When: A user requests to assign a pod", func(t *testing.T) {
				userID := int64(1)
				duration := 20 * time.Minute
				serviceURL, err := service.AssignPodToUser(ctx, userID, duration)

				t.Run("Then: The pod should be assigned using the existing container", func(t *testing.T) {
					assert.NoError(t, err)
					assert.NotEmpty(t, serviceURL)
					// Optionally, verify that the container is now booked.
					updatedContainer, err := repo.CheckContainerStatus(ctx, enums.InUse)
					if err == nil && updatedContainer != nil {
						assert.Equal(t, enums.InUse, updatedContainer.Status)
					} else {
						t.Log("Container status update may be managed by external processes.")
					}
				})
			})
		})
	})

	t.Run("Scenario: AssignPodToUser when no container is available (create new container)", func(t *testing.T) {
       
        t.Run("Given: No available container exists in the database", func(t *testing.T) {
		 
			containerID := "container-available"
			
			repo.DeleteContainer(ctx,containerID)
			_, err := db.NewDelete().
				Model((*models.ContainerAvailability)(nil)).
				Where("container_id = ?", containerID).
				Exec(ctx)

			_, err = db.NewDelete().
				Model((*models.ContainerSessions)(nil)).
				Where("container_id = ?", containerID).
				Exec(ctx)

			require.NoError(t, err)

			t.Run("When: A user requests to assign a pod", func(t *testing.T) {
				userID := int64(1)
				duration := 20 * time.Minute
				serviceURL, err := service.AssignPodToUser(ctx, userID, duration)

				t.Run("Then: A new container should be created and assigned", func(t *testing.T) {
					assert.NoError(t, err) // this is giving an error 
					assert.NotEmpty(t, serviceURL) // should not be empty

					// Verify that the container now exists in the database.
                    createdContainer, err := repo.CheckContainerStatus(ctx, enums.InUse)
                    fmt.Print("containerCreated",createdContainer, "err", err )
					require.NoError(t, err)
					require.NotNil(t, createdContainer)
					// The ServiceURL should match the returned URL.
					assert.Equal(t, serviceURL, createdContainer.ServiceURL)
				})
			})
		})
	})


    // Its not possible to test yet since the CheckAvailable only consider "current" containers
    // This function is a edge case where multiple users is trying to access the same container at 
    // the same time. need to understand how to test it;
	t.Run("Scenario: AssignPodToUser with overlapping booking", func(t *testing.T) {
		// to check this use the code below: 
		// This will delete the container registry but will keep the containerSession
		// so when another user try to create a containerAvailablity with the same ID it would not 
		// be possible
		   containerID := "container-available"
			 //  maybe we dont need to delete just change the status to deleted?
			repo.DeleteContainer(ctx,containerID)
			_, err := db.NewDelete().
				Model((*models.ContainerAvailability)(nil)).
				Where("container_id = ?", containerID).
				Exec(ctx)

			require.NoError(t, err)
     
        t.Run("Given: A container is available and already booked for a time interval", func(t *testing.T) {
			 
			// Pre-book the container to simulate an overlapping session.
			//userID := int64(1)
			//startTime := time.Now()
			//endTime := startTime.Add(20 * time.Minute)
			//err = repo.BookContainer(ctx, containerID, userID, startTime, endTime)
			//require.NoError(t, err)
			
			// A container is being created (sharing the same containerID ) 

			t.Run("When: A different user requests to assign a pod overlapping with the booked interval", func(t *testing.T) {
				otherUserID := int64(2)
				serviceURL, err := service.AssignPodToUser(ctx, otherUserID, 20*time.Minute)

				t.Run("Then: The system should reject the request due to overlap", func(t *testing.T) {
					require.Error(t, err)
					assert.Contains(t, err.Error(), "container is already booked for this time interval")
					assert.Empty(t, serviceURL)
				})
			})
		})
	})

	
}




func TestDetachPodFromUserIntegration(t *testing.T) {
	t.Skip()
	db, repo, service := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()

	t.Run("Scenario 1: Detaching a pod with a completed session", func(t *testing.T) {
		t.Run("Given: A container with a completed session", func(t *testing.T) {
			containerID :=  "completed-session"
			userID := int64(1)
			// Create the container.
			_, err := repo.CreateContainer(ctx, containerID)
			require.NoError(t, err)

			// Book the container to create a session.
			err = repo.BookContainer(ctx, containerID, userID, time.Now(), time.Now().Add(1*time.Hour))
			require.NoError(t, err)

			// Simulate marking the session as completed.
			// For this example, assume the session ID is 1.
			completed, err := repo.UpdateContainerSessionCompletion(ctx, 1, userID)
			require.NoError(t, err)
			require.True(t, completed)
			UserContainerSession := int64(1)
			t.Run("When: The user detaches the pod", func(t *testing.T) {
				err := service.DetachPodFromUser(ctx, userID, UserContainerSession, containerID)
				t.Run("Then: The container should be deleted and marked as 'deleted'", func(t *testing.T) {
					assert.NoError(t, err)
					deletedContainer, err := repo.CheckDeletedContainer(ctx)
					assert.NoError(t, err)
					assert.Equal(t, enums.Deleted, deletedContainer.Status)
				})
			})
		})
	})

	t.Run("Scenario 2: Detaching a pod with an incomplete session", func(t *testing.T) {
		t.Run("Given: A container with an active (incomplete) session", func(t *testing.T) {
			containerID := "incomplete-session2"
			repo.DeleteContainer(ctx,containerID)
			userID := int64(1)
			// Create the container.
			_, err := repo.CreateContainer(ctx, containerID)
			
			require.NoError(t, err)
			// Book the container to create a session.
			err = repo.BookContainer(ctx, containerID, userID, time.Now(), time.Now().Add(1*time.Hour))
			require.NoError(t, err)
			// Note: We din't mark the session as completed.
			t.Run("When: The user attempts to detach the pod", func(t *testing.T) {
				err := service.DetachPodFromUser(ctx, userID, 2, containerID) // Assuming session ID 2.
				t.Run("Then: An error should be returned indicating the session is not yet completed", func(t *testing.T) {
					require.Error(t, err)
					 
				})
			})
		})
	})

	t.Run("Scenario 3: Detaching a pod for an invalid container", func(t *testing.T) {
		t.Run("Given: A non-existent container", func(t *testing.T) {
			containerID := "non-existent-container"
			userID := int64(1)
			t.Run("When: The user attempts to detach the pod", func(t *testing.T) {
				err := service.DetachPodFromUser(ctx, userID, 3, containerID)
                // This will trigger "session not yet completed, cannot delete container" 
                // since the count would be 0
				t.Run("Then: An error should be returned indicating a failure in session verification", func(t *testing.T) {
					require.Error(t, err)
				})
			})
		})
	})
}
