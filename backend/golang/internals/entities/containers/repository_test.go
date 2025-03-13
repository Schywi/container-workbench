package containers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	 
)

 

func TestContainerRepository(t *testing.T) {
    t.Skip()
    db, repo , _:= setupTestDB(t)
    
    t.Run("Given: A new container creation request", func(t *testing.T) {
        containerID :=   "new-container-1"

        t.Run("When: Creating a container", func(t *testing.T) {
            serviceURL, err := repo.CreateContainer(context.Background(), containerID)

            t.Run("Then: The container should be created successfully", func(t *testing.T) {
                assert.NoError(t, err)
                assert.NotEmpty(t, serviceURL)

                createdContainer, err := repo.CheckAvailableContainer(context.Background())
                assert.NoError(t, err)
                assert.NotNil(t, createdContainer)
                assert.Equal(t, "available", createdContainer.Status)
                assert.Equal(t, serviceURL, createdContainer.ServiceURL)
            })
        })
    })

    // Depends on the previous test created 
    t.Run("Given: An available container in the database", func(t *testing.T) {
       
       container := &ContainerAvailability{}
       ctx := context.Background()
       
        t.Run("When: Checking for an available container", func(t *testing.T) {
            availableContainer, err := repo.CheckAvailableContainer(context.Background())
            container = availableContainer
            t.Run("Then: It should return the available container", func(t *testing.T) {
                assert.NoError(t, err)
                assert.NotNil(t, availableContainer)
                assert.Equal(t, StatusAvailable, availableContainer.Status)
            })
        })

        t.Run("When: Booking the container for a user", func(t *testing.T) {
            
            assert.NotNil(t,container)
            userID := int64(1)
            startTime := time.Now()
            endTime := startTime.Add(20 * time.Minute)
            _,err := repo.BookContainer(ctx, container.ContainerID, userID, startTime, endTime)

            t.Run("Then: The container should be marked as 'in-use'", func(t *testing.T) {
                assert.NoError(t, err)

                booked, err := repo.CheckContainerStatus(ctx,StatusInUse)
                assert.NoError(t, err)
                available, err := repo.CheckAvailableContainer(ctx)
                fmt.Print("Booked", booked, "available", available)
                assert.Error(t, err)
                assert.Nil(t, available)  
                assert.Equal(t, StatusInUse, booked.Status)
            })
        })

        t.Run("When: Checking for overlapping bookings", func(t *testing.T) {
            overlapping, err := repo.CheckOverlap(context.Background(), container.ContainerID, time.Now(), time.Now().Add(10*time.Minute))
            fmt.Print("Overlaping", overlapping)
            t.Run("Then: It should detect an overlap", func(t *testing.T) {
                assert.NoError(t, err)
                assert.True(t, overlapping)
            })
        })

        
    })

   

    t.Run("Given: A container that does not exist", func(t *testing.T) {
        t.Run("When: Trying to book the container", func(t *testing.T) {
            _,err := repo.BookContainer(context.Background(), "non-existent", 1, time.Now(), time.Now().Add(10*time.Minute))

            t.Run("Then: It should return an error", func(t *testing.T) {
                assert.Error(t, err)
            })
        })
    })

  
  // What if I try to delete a ContainerID that does not exist?
    t.Run("Given: A container with an active session", func(t *testing.T) {
        // it wrong because it should have the Prefix
        session := &ContainerSessions{
            ContainerID: "session-container",
            UserID:      2,
            StartTime:   time.Now().Add(-30 * time.Minute),
            EndTime:     time.Now().Add(30 * time.Minute),
            Status:      StatusStarted,
        }
        _, err := db.NewInsert().Model(session).Exec(context.Background())
        require.NoError(t, err)

        t.Run("When: Checking session completion", func(t *testing.T) {
            completed, err := repo.VerifyContainerSessionCompletion(context.Background(), session.ID, session.UserID)

            t.Run("Then: It should return false (not completed yet)", func(t *testing.T) {
                assert.NoError(t, err)
                assert.False(t, completed)
            })
        })

        t.Run("When: Updating session to completed", func(t *testing.T) {
            updated, err := repo.UpdateContainerSessionCompletion(context.Background(), session.ID, session.UserID)

            t.Run("Then: The session should be marked as completed", func(t *testing.T) {
                assert.NoError(t, err)
                assert.True(t, updated)

                completed, err := repo.VerifyContainerSessionCompletion(context.Background(), session.ID, session.UserID)
                assert.NoError(t, err)
                assert.True(t, completed)
            })
        })
    })

    delStatus := StatusDeleted
    t.Run("Given: A container scheduled for deletion", func(t *testing.T) {
        containerID := "new-container-1"
        //  containerID := "new-container"
        ctx := context.Background()
        // This would create duplicated containerID, is this a problem?
        // When Sqlite does not find a value it returns error.
      
        t.Run("When: Deleting the container", func(t *testing.T) {
            err := repo.DeleteContainer(context.Background(), containerID)

            t.Run("Then: The container should be marked as deleted", func(t *testing.T) {
                assert.NoError(t, err)

                deletedContainer, err := repo.CheckContainerStatus(ctx, delStatus)
                assert.NoError(t, err)
                assert.NotNil(t, deletedContainer)
                assert.Equal(t, delStatus, deletedContainer.Status)
            })
        })
    })

    t.Run("Given: A container marked as deleted", func(t *testing.T) {
        ctx := context.Background()

        t.Run("When: Checking for a deleted container", func(t *testing.T) {
            container, err := repo.CheckContainerStatus(ctx, delStatus)
            t.Run("Then: It should return the deleted container", func(t *testing.T) {
                assert.NoError(t, err)
                assert.NotNil(t, container)
                assert.Equal(t, delStatus, container.Status)
            })
        })
    })

  
}

 
 

func TestFindContainerSessionByUserID(t *testing.T) {
    t.Skip()
    ctx := context.Background()
    db, repo , _:= setupTestDB(t)
 
	userID := int64(1)
	v := validator.New()
	// Insert test data using the generic insertModel.
	session := &ContainerSessions{
		UserID: userID,
	}
	sessionID, err := insertModel(ctx, db, session, v)
	require.NoError(t, err)
	session.ID = sessionID // update the session's ID

	excalidrawData := &ExcalidrawSessionData{
		ContainerSessionID: sessionID,
        UserID: userID,
		Elements:           `{"test": "data"}`,
		State:              `{"state": "default"}`,
	}
	excalidrawID, err := insertModel(ctx, db, excalidrawData, v)
	require.NoError(t, err)
	excalidrawData.ID = excalidrawID

	// Cleanup inserted test data after the test ends.
	t.Cleanup(func() {
		_, err := db.NewDelete().Model(excalidrawData).Where("id = ?", excalidrawData.ID).Exec(ctx)
		if err != nil {
			t.Logf("cleanup error deleting ExcalidrawSessionData: %v", err)
		}
		_, err = db.NewDelete().Model(session).Where("id = ?", session.ID).Exec(ctx)
		if err != nil {
			t.Logf("cleanup error deleting ContainerSessions: %v", err)
		}
	})

	t.Run("Given: A user ID with an existing ContainerSession", func(t *testing.T) {
		t.Run("When: FindContainerSessionByUserID is called", func(t *testing.T) {
			result, err := repo.FindContainerSessionByUserID(ctx, userID)
			t.Run("Then: It should return the ContainerSession with related ExcalidrawSessionData", func(t *testing.T) {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, userID, result.UserID)
				assert.NotNil(t, result.ExcalidrawSessionData)
				assert.Equal(t, excalidrawData.Elements, result.ExcalidrawSessionData.Elements)
			})
		})
	})

    expectedRows:= int64(0)
	t.Run("Given: An existing ExcalidrawSessionData", func(t *testing.T) {
		newData := &ExcalidrawSessionData{
			ID:       excalidrawData.ID,
			Elements: `{"updated": "data"}`,
			State:    excalidrawData.State,
		}

		t.Run("When: UpdateExcalidrawSessionData is called", func(t *testing.T) {
			rows, err := repo.UpdateExcalidrawSessionData(ctx, newData)
			require.NoError(t, err)
			t.Run("Then: It should update the ExcalidrawSessionData without error", func(t *testing.T) {
				assert.Greater(t, rows, expectedRows)
			})
		})
	})

	t.Run("Given: A non-existing ExcalidrawSessionData", func(t *testing.T) {
		newData := &ExcalidrawSessionData{
			ID:       12345, // Non-existing ID
			Elements: `{"updated": "data"}`,
			State:    `{"state": "default"}`,
		}
		t.Run("When: UpdateExcalidrawSessionData is called", func(t *testing.T) {
			rows, err := repo.UpdateExcalidrawSessionData(ctx, newData)
			t.Run("Then: It should return an error and zero rows updated", func(t *testing.T) {
				require.Error(t, err)
				assert.Equal(t, expectedRows, rows)
			})
		})
	})

	t.Run("Given: A user ID with no ContainerSession", func(t *testing.T) {
		nonExistingUserID := int64(2)
		t.Run("When: FindContainerSessionByUserID is called", func(t *testing.T) {
			result, err := repo.FindContainerSessionByUserID(ctx, nonExistingUserID)
			t.Run("Then: It should return nil and no error", func(t *testing.T) {
				assert.NoError(t, err)
				assert.Nil(t, result)
			})
		})
	})
}
