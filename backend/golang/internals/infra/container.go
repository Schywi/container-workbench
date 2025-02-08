
package infra

import (
    "context"
    "time"
    "fmt"
    "errors"
    "database/sql"

    "go_fullstack/internals/helpers"
    "go_fullstack/internals/models"
    "go_fullstack/internals/enums"
    "github.com/uptrace/bun"

  
   "go_fullstack/internals/dto"
)

type ContainerRepository struct {
    db *bun.DB
    kn *KnativeClient
}

func NewContainerRepository(db *bun.DB, kn *KnativeClient) *ContainerRepository {
    return &ContainerRepository{db: db, kn: kn}
}

// CheckAvailableContainer checks for an available container
// in SQLITE and pg with bun orm when no rows are found it retuns an error
func (r *ContainerRepository) CheckAvailableContainer(ctx context.Context) (*models.ContainerAvailability, error) {
    var container models.ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        // why this query is in this way? why not Where("status IN (?, ?)", "free", "available").
        //AND (last_used IS NULL OR last_used > ?) time.Now().Add(-5*time.Minute)
        Where("status = ? ", enums.Available).
        Limit(1).
        Scan(ctx)
    if errors.Is(err, sql.ErrNoRows) {
            return nil, nil
    } 

    if err != nil {
        return nil, err
    }
    
    return &container, nil
}

// There is a problem when no rows are found it return an error
func (r *ContainerRepository) CheckContainerStatus(ctx context.Context, status enums.ContainerAvailabilityStatus) (*models.ContainerAvailability, error) {
    var container models.ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        Where("status = ? ", status).
        Limit(1).
        Scan(ctx)
        
    if errors.Is(err, sql.ErrNoRows) {
            return nil, nil
    } 
    if err != nil {
        return nil, err
    }
    return &container, nil
}





// need to enhance godoc
// CreateContainer creates a new Knative service and updates the database
func (r *ContainerRepository) CreateContainer(ctx context.Context, containerID string) (string, error) {
    if !helpers.IsValidPrefix(containerID) {
		return "", errors.New("invalid prefix: must start with a lowercase letter , contain only [a-z0-9-] amd be less than 62 characters")
	}
    
    serviceURL, err := r.kn.CreateService(ctx, containerID)
    if err != nil {
        return "", err
    }

    newContainer := &models.ContainerAvailability{
        Status:      enums.Available,
        ContainerID: containerID,
       // LastUsed:    nil, // maybe this is for reusing the container instead of removing it
        ServiceURL:  serviceURL,
    }
    _, err = r.db.NewInsert().Model(newContainer).Exec(ctx)
    return serviceURL, err
}

// BookContainer marks a container as in-use/scheduled
// Should we understand which erros are more frequent and create custom error messages?
func (r *ContainerRepository) BookContainer(ctx context.Context, containerID string, userID int64, start time.Time, end time.Time) error {
    
    err := r.UpdateContainerStatus(ctx, containerID, enums.InUse)
    if err != nil {
        return err
    }

    // Create session
    newSession := &models.ContainerSessions{
        ContainerID: containerID,
        UserID:      userID,
        StartTime:   start,
        EndTime:     end,
        Status:  enums.Started,
    }

    return r.InsertContainerSession(ctx,newSession)
}

func (r *ContainerRepository) InsertContainerSession(ctx context.Context, session *models.ContainerSessions) error {
    result, err := r.db.NewInsert().Model(session).Exec(ctx)
    if err != nil {
        return fmt.Errorf("failed to insert container session: %w", err)
    }
    rows,_ := result.RowsAffected()
    // do we need to do somehing if this function return an error?
    if rows == 0 {
        return fmt.Errorf("no container session was inserted")
    }
    return nil
}


// Generic function to insert a model into the database
func InsertModel[T any](ctx context.Context, db *bun.DB, model *T) error {
    if err := dto.Validate.Struct(model); err != nil {
		return fmt.Errorf("validation failed for %T: %w", model, err)
	}

    result, err := db.NewInsert().Model(model).Exec(ctx)
    if err != nil {
        return fmt.Errorf("failed to insert %T: %w", model, err)
    }

    rows, _ := result.RowsAffected()
    if rows == 0 {
        return fmt.Errorf("no %T was inserted", model)
    }
    return nil
}

// CheckOverlap checks for any overlapping bookings
// It depends: we could check for any users who have booked in that time interval
// Or we could see if the user already have booked to that day or time interval
// Here there is not limit on the amount of books that the user can do daily.
// the dates should be in UTC (so it's independant of timezone)
func (r *ContainerRepository) CheckOverlap(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
    if !startTime.Before(endTime) {
        return false, fmt.Errorf("invalid time interval: startTime must be before endTime")
    }

    count, err  := r.db.NewSelect().
        Model((*models.ContainerSessions)(nil)).
        Where("container_id LIKE ?", containerID). // can this lead to problems?
        Where("((start_time < ? AND end_time > ?) OR (start_time < ? AND end_time > ?))",
            endTime, startTime, startTime, endTime).
        Count(ctx)

  
    if err != nil {
        return false, fmt.Errorf("failed to count overlapping container sessions for container %s: %w", containerID, err)
    }

    return count > 0, nil
}



// ReleaseContainer marks a container as available
func (r *ContainerRepository) ReleaseContainer(ctx context.Context, containerID string) error {
    _, err := r.db.NewUpdate().
        Model(&models.ContainerAvailability{}).
        Set("status = ?", enums.Available).
        Set("last_used = ?", time.Now()).
        Where("container_id = ?", containerID).
        Exec(ctx)
    return err
}



// Sqlite/pg send an error when no rows are found on select but do not sent anything on update
// UpdateContainerStatus updates the status of a container in the database.
func (r *ContainerRepository) UpdateContainerStatus(ctx context.Context, containerID, status enums.ContainerAvailabilityStatus) error {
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
        updateErr := r.UpdateContainerStatus(ctx, containerID, enums.DeleteFailed)
        if updateErr != nil {
            return fmt.Errorf("knative deletion failed: %w; failed to update DB status: %v", err, updateErr)
        }
        return fmt.Errorf("knative deletion failed: %w", err)
    }

    // If deletion succeeds, update status to "deleted"
    return r.UpdateContainerStatus(ctx, containerID, enums.Deleted)
}


 

func (r *ContainerRepository) VerifyContainerSessionCompletion(ctx context.Context, id int64, userID int64) (bool, error) {
    count, err := r.db.NewSelect().
        Model((*models.ContainerSessions)(nil)).
        Where("id = ? AND user_id = ? AND status = ?", id, userID, enums.Completed).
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
        Set("status = ?", enums.Completed).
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
        Where("status = ?", enums.Deleted).
        Limit(1).
        Scan(ctx)
    if err != nil {
        return nil, err
    }
    return &container, nil
}




