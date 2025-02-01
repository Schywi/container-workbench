package infra

import (
    "context"
    "testing"
    "time"

    "github.com/uptrace/bun"
  
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"

   "go_fullstack/internals/models"
)

func setupTestDB(t *testing.T) (*bun.DB, *ContainerRepository) {
    db := SetupSQLite()
    knative, err := NewKnativeClient()
    require.NoError(t, err)
    // Create tables , drop tables if exist
	err = db.ResetModel(context.Background(), 
		(*models.ContainerSessions)(nil), 
		(*models.ContainerAvailability)(nil),
	)
	require.NoError(t, err)

    repo := NewContainerRepository(db,knative)
    return db, repo
}

 
 
// Need to test and fix this , could lead to problems with database insertions
func TestContainerRepositoryIntegration(t *testing.T) {
    db, repo := setupTestDB(t)
    defer db.Close()

    t.Run("Given: A container created in the database", func(t *testing.T) {
        container := &models.ContainerAvailability{ID: 1, Status: "available"}
        _, err := db.NewInsert().Model(container).Exec(context.Background())
        require.NoError(t, err)

        t.Run("When: Check available container", func(t *testing.T) {
            availableContainer, err := repo.CheckAvailableContainer(context.Background())
            
            t.Run("Then: We should find the free container", func(t *testing.T) {
                assert.NoError(t, err)
                assert.NotNil(t, availableContainer)
                assert.Equal(t, "available", availableContainer.Status)
            })
        })

        t.Run("When: Booking the container for a user", func(t *testing.T) {
            userID := int64(1)
            startTime := time.Now()
            endTime := startTime.Add(20 * time.Minute)

            err = repo.BookContainer(context.Background(), container.ContainerID, userID, startTime, endTime)

            t.Run("Then: The container status should now be 'scheduled'", func(t *testing.T) {
                assert.NoError(t, err)
                bookedContainer, err := repo.CheckAvailableContainer(context.Background())
                assert.NoError(t, err)
                assert.Equal(t, "scheduled", bookedContainer.Status)
            })
        })
    })

    t.Run("Given: User books the container", func(t *testing.T) {
        userID := int64(1)
        startTime := time.Now()
        endTime := startTime.Add(20 * time.Minute)

        container := &models.ContainerAvailability{ID: 1, Status: "available"}
        _, err := db.NewInsert().Model(container).Exec(context.Background())
        require.NoError(t, err)

        t.Run("When: A user has already booked the container", func(t *testing.T) {
            err = repo.BookContainer(context.Background(), container.ContainerID, userID, startTime, endTime)
            require.NoError(t, err)

            t.Run("And: The system checks for overlap with a new booking request", func(t *testing.T) {
                overlap, err := repo.CheckOverlap(context.Background(), container.ContainerID, startTime.Add(10*time.Minute), endTime.Add(10*time.Minute))

                t.Run("Then: We should find an overlap", func(t *testing.T) {
                    assert.NoError(t, err)
                    assert.True(t, overlap)
                })
            })
        })

        t.Run("When: Another user attempts to book the container after the first booking ends", func(t *testing.T) {
            //userID2 := int64(2)
            nonConflictingStartTime := time.Now().Add(30 * time.Minute)
            nonConflictingEndTime := nonConflictingStartTime.Add(20 * time.Minute)

            t.Run("And: The system checks for overlap with a non-conflicting booking request", func(t *testing.T) {
                overlap, err := repo.CheckOverlap(context.Background(), container.ContainerID, nonConflictingStartTime, nonConflictingEndTime)

                t.Run("Then: We should not find any overlap", func(t *testing.T) {
                    assert.NoError(t, err)
                    assert.False(t, overlap)
                })
            })
        })
    })
}



