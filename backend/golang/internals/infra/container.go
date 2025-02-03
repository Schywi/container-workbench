
package infra

import (
    "context"
    "time"
    "fmt"

    "go_fullstack/internals/models"
    "github.com/uptrace/bun"
)

type ContainerRepository struct {
    db *bun.DB
    kn *KnativeClient
}

func NewContainerRepository(db *bun.DB, kn *KnativeClient) *ContainerRepository {
    return &ContainerRepository{db: db, kn: kn}
}

// CheckAvailableContainer checks for an available container
func (r *ContainerRepository) CheckAvailableContainer(ctx context.Context) (*models.ContainerAvailability, error) {
    var container models.ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        // why this query is in this way? why not Where("status IN (?, ?)", "free", "available").
        //AND (last_used IS NULL OR last_used > ?) time.Now().Add(-5*time.Minute)
        Where("status = ? ", "available").
        Limit(1).
        Scan(ctx)
    if err != nil {
        return nil, err
    }
    return &container, nil
}

// need to enhance godoc
// CreateContainer creates a new Knative service and updates the database
func (r *ContainerRepository) CreateContainer(ctx context.Context, containerID string) (string, error) {
    serviceURL, err := r.kn.CreateService(ctx, containerID)
    if err != nil {
        return "", err
    }

    newContainer := &models.ContainerAvailability{
        Status:      "available",
        ContainerID: containerID,
       // LastUsed:    nil, // maybe this is for reusing the container instead of removing it
        ServiceURL:  serviceURL,
    }
    _, err = r.db.NewInsert().Model(newContainer).Exec(ctx)
    return serviceURL, err
}

// BookContainer marks a container as in-use/scheduled
func (r *ContainerRepository) BookContainer(ctx context.Context, containerID string, userID int64, start time.Time, end time.Time) error {
    _, err := r.db.NewUpdate().
    // why not just update the struct and pass it? so we do not use SET?
        Model(&models.ContainerAvailability{}). // why not use &models.ContainerAvailability{ID: containerID, Status: "scheduled"}
        Set("status = ?", "in-use").
        Set("user_id = ?", userID).
        Set("start_time = ?", start).
        Set("end_time = ?", end).
        Where("container_id = ?", containerID).
        Exec(ctx)
        
     
    if err != nil {
        return err
    }

    // Create session
    newSession := &models.ContainerSessions{
        ContainerID: containerID,
        UserID:      userID,
        StartTime:   start,
        EndTime:     end,
        Status: "started",
    }

    _, err = r.db.NewInsert().Model(newSession).Exec(ctx)
        
    return err
}


// CheckOverlap checks for any overlapping bookings
// It depends: we could check for any users who have booked in that time interval
// Or we could see if the user already have booked to that day or time interval
// Here there is not limit on the amount of books that the user can do daily.
func (r *ContainerRepository) CheckOverlap(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
    count, err := r.db.NewSelect().
        Model((*models.ContainerSessions)(nil)).
        // should this check based  on userID?
        Where("container_id = ? AND ((start_time < ? AND end_time > ?) OR (start_time < ? AND end_time > ?))", 
            containerID, endTime, startTime, startTime, endTime).
        Count(ctx) 

    if err != nil {
        return false, err
    }

    return count > 0, nil
}



// ReleaseContainer marks a container as available
func (r *ContainerRepository) ReleaseContainer(ctx context.Context, containerID string) error {
    _, err := r.db.NewUpdate().
        Model(&models.ContainerAvailability{}).
        Set("status = ?", "available").
        Set("last_used = ?", time.Now()).
        Where("container_id = ?", containerID).
        Exec(ctx)
    return err
}



// UpdateContainerStatus updates the status of a container in the database.
func (r *ContainerRepository) UpdateContainerStatus(ctx context.Context, containerID, status string) error {
    result, err := r.db.NewUpdate().
        Model(&models.ContainerAvailability{}).
        Set("status = ?", status).
       // Set("last_used = ?", time.Now()).
        Where("container_id = ?", containerID).
        Exec(ctx)

    // Check if any rows were affected
    rowsAffected, _ := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to update status for container %s: %w", containerID, err)
    }
    if rowsAffected == 0 {
        return fmt.Errorf("container %s not found in database", containerID)
    }

    return nil
}

// DeleteContainer deletes a Knative service and updates the database
func (r *ContainerRepository) DeleteContainer(ctx context.Context, containerID string) error {
    err := r.kn.DeleteService(ctx, containerID)
    if err != nil {
        // If Knative deletion fails, update status to "delete-failed"
        updateErr := r.UpdateContainerStatus(ctx, containerID, "delete-failed")
        if updateErr != nil {
            return fmt.Errorf("knative deletion failed: %w; failed to update DB status: %v", err, updateErr)
        }
        return fmt.Errorf("knative deletion failed: %w", err)
    }

    // If deletion succeeds, update status to "deleted"
    return r.UpdateContainerStatus(ctx, containerID, "deleted")
}


 

func (r *ContainerRepository) VerifyContainerSessionCompletion(ctx context.Context, id int64, userID int64) (bool, error) {
    count, err := r.db.NewSelect().
        Model((*models.ContainerSessions)(nil)).
        Where("id = ? AND user_id = ? AND status = ?", id, userID, "completed").
        Count(ctx) 

    if err != nil {
        return false, err
    }
    
    return count > 0, nil
}

func (r *ContainerRepository) UpdateContainerSessionCompletion(ctx context.Context, id int64, userID int64) (bool, error) {
    // Update the container status to "completed"
    result, err := r.db.NewUpdate().
        Model(&models.ContainerSessions{}).
        Set("status = ?", "completed").
        Where("id = ? AND user_id = ?", id, userID).
        Exec(ctx)

    if err != nil {
        return false, err
    }

    // Check if any rows were updated
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return false, err
    }

    return rowsAffected > 0, nil
}


// CheckAvailableContainer checks for an available container
func (r *ContainerRepository) CheckDeletedContainer(ctx context.Context) (*models.ContainerAvailability, error) {
    var container models.ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        Where("status = ?", "deleted").
        Limit(1).
        Scan(ctx)
    if err != nil {
        return nil, err
    }
    return &container, nil
}




