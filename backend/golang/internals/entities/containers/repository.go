
package containers

import (
    "context"
    "time"
    "fmt"
    "errors"
   "database/sql"

    "github.com/uptrace/bun"
  
    knc  "github.com/Schywi/artisy/internals/infra/knative" 
    "github.com/Schywi/artisy/internals/infra/minio" 
    
)

 
 
// ModelWithID is a constraint that requires the model to expose a GetID method.
type ModelWithID interface {
	GetID() int64
}

type Repository interface {
    PutPresignedURL(ctx context.Context,prefix string, expiry time.Duration) (string, error) 

    GenerateKnativeServiceName() (string, error) 
    CheckAvailableContainer(ctx context.Context) (*ContainerAvailability, error)
    CheckContainerStatus(ctx context.Context, status ContainerAvailabilityStatus) (*ContainerAvailability, error)
    CreateContainer(ctx context.Context, containerID string) (string, error)
    BookContainer(ctx context.Context, containerID string, userID string, start time.Time, end time.Time) (int64, error)
    InsertContainerSession(ctx context.Context, session *ContainerSessions) (int64,error) 
    CheckOverlap(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error)
    UpdateContainerStatus(ctx context.Context, containerID, status ContainerAvailabilityStatus) error
    DeleteContainer(ctx context.Context, containerID string) error 
    VerifyContainerSessionCompletion(ctx context.Context, id int64, userID string) (bool, error) 
    UpdateContainerSessionCompletion(ctx context.Context, id int64, userID string) (bool, error)
    CheckDeletedContainer(ctx context.Context) (*ContainerAvailability, error)
    SaveExcalidrawSessionData(ctx context.Context, sessionData *ExcalidrawSessionData) (int64,error) 
    FindContainerSessionByUserID(ctx context.Context, userID string) (*ContainerSessions, error)
    UpdateExcalidrawSessionData(ctx context.Context, data *ExcalidrawSessionData) (int64, error) 
}

// type repository struct {} should be this instead
type repository struct {
    db *bun.DB
    kn *knc.KnativeClient
    mnc *minio.Client

    vld  Validator
}

func NewRepository(db *bun.DB, kn *knc.KnativeClient,  vld  Validator, minio *minio.Client) *repository {
    return &repository{db: db, kn: kn, vld: vld, mnc:  minio}
}

func (r *repository) PutPresignedURL(ctx context.Context,prefix string, expiry time.Duration) (string, error) {
    name:= "drawing.png"
    bucket := minio.BucketDrawings

    url, err := r.mnc.GetPresignedPutURL(ctx,bucket,prefix,name,expiry)
    if err != nil {
        return "", fmt.Errorf("failed to generate presigned GET URL for %s: %w", name, err)
    }

    return url,nil
}



func (r *repository) GenerateKnativeServiceName() (string, error) {
return r.kn.GenerateKnativeServiceName(knc.ArtPod)
}

// CheckAvailableContainer checks for an available container
// in SQLITE and pg with bun orm when no rows are found it retuns an error
func (r *repository) CheckAvailableContainer(ctx context.Context) (*ContainerAvailability, error) {
    var container ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        // why this query is in this way? why not Where("status IN (?, ?)", "free", "available").
        //AND (last_used IS NULL OR last_used > ?) time.Now().Add(-5*time.Minute)
        Where("status = ? ", StatusAvailable).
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
func (r *repository) CheckContainerStatus(ctx context.Context, status ContainerAvailabilityStatus) (*ContainerAvailability, error) {
    var container ContainerAvailability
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
func (r *repository) CreateContainer(ctx context.Context, containerID string) (string, error) {
    if !r.kn.IsValidPrefix(containerID) {
		return "", errors.New("invalid prefix: must start with a lowercase letter , contain only [a-z0-9-] amd be less than 62 characters")
	}
    
    
    serviceURL, err := r.kn.CreateService(ctx, containerID)
    if err != nil {
        return "", err
    }

    newContainer := &ContainerAvailability{
        Status:      StatusAvailable,
        ContainerID: string(containerID),
       // LastUsed:    nil, // maybe this is for reusing the container instead of removing it
        ServiceURL:  serviceURL,
    }
    _, err = r.db.NewInsert().Model(newContainer).Exec(ctx)
    return serviceURL, err
}

// BookContainer marks a container as in-use/scheduled
// Should we understand which erros are more frequent and create custom error messages?
func (r *repository) BookContainer(ctx context.Context, containerID string, userID string, start time.Time, end time.Time) (int64 , error)  {
    
    err := r.UpdateContainerStatus(ctx, containerID, StatusInUse)
    if err != nil {
        return 0, err
    }

    // Create session
    newSession := &ContainerSessions{
        ContainerID: containerID,
        UserID:      userID,
        StartTime:   start,
        EndTime:     end,
        Status:  StatusStarted,
    }



    sessionID ,err :=  r.InsertContainerSession(ctx,newSession)
    if err != nil {
        return  0, fmt.Errorf("failed to create container session: %w", err)
    }
      // Create ExcalidrawSessionData
      excalidrawSessionData := &ExcalidrawSessionData{
        ContainerSessionID: sessionID, 
        UserID: userID,
        Elements:           "[]",               // Empty JSON array as string
        State:              "{}",               // Empty JSON object as string
        ImageUrl:           "",                 // Empty string for now
    }
  
    return   r.SaveExcalidrawSessionData(ctx,excalidrawSessionData)

}

func (r *repository) InsertContainerSession(ctx context.Context, session *ContainerSessions) (int64, error) {
    return insertModel(ctx, r.db, session, r.vld)
}


// Generic function to insert a model into the database
// should return the insert id
func insertModel[T ModelWithID](ctx context.Context, db *bun.DB, model T,  vld Validator ) (int64 , error) {
    if err := vld.Struct(model); err != nil {
		return 0, fmt.Errorf("validation failed for %T: %w", model, err)
	}

    result, err := db.NewInsert().Model(model).Exec(ctx)
    if err != nil {
        return 0, fmt.Errorf("failed to insert %T: %w", model, err)
    }

    rows, _ := result.RowsAffected()
    if rows == 0 {
        return 0, fmt.Errorf("no %T was inserted", model)
    }

    id := model.GetID()
	if id == 0 {
		return 0, fmt.Errorf("no %T was inserted", model)
	}
    return id, nil
}

// CheckOverlap checks for any overlapping bookings
// It depends: we could check for any users who have booked in that time interval
// Or we could see if the user already have booked to that day or time interval
// Here there is not limit on the amount of books that the user can do daily.
// the dates should be in UTC (so it's independant of timezone)
func (r *repository) CheckOverlap(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
    if !startTime.Before(endTime) {
        return false, fmt.Errorf("invalid time interval: startTime must be before endTime")
    }

    count, err  := r.db.NewSelect().
        Model((*ContainerSessions)(nil)).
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
func (r *repository) ReleaseContainer(ctx context.Context, containerID string) error {
    _, err := r.db.NewUpdate().
        Model(&ContainerAvailability{}).
        Set("status = ?", StatusAvailable).
        Set("last_used = ?", time.Now()).
        Where("container_id = ?", containerID).
        Exec(ctx)
    return err
}



// Sqlite/pg send an error when no rows are found on select but do not sent anything on update
// UpdateContainerStatus updates the status of a container in the database.
func (r *repository) UpdateContainerStatus(ctx context.Context, containerID, status ContainerAvailabilityStatus) error {
    result, err := r.db.NewUpdate().
        Model(&ContainerAvailability{}).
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
func (r *repository) DeleteContainer(ctx context.Context, containerID string) error {
    err := r.kn.DeleteService(ctx, containerID)
    if err != nil {
        // If Knative deletion fails, update status to "delete-failed"
        updateErr := r.UpdateContainerStatus(ctx, containerID, StatusDeleteFailed)
        if updateErr != nil {
            return fmt.Errorf("knative deletion failed: %w; failed to update DB status: %v", err, updateErr)
        }
        return fmt.Errorf("knative deletion failed: %w", err)
    }

    // If deletion succeeds, update status to "deleted"
    return r.UpdateContainerStatus(ctx, containerID, StatusDeleted)
}


 

func (r *repository) VerifyContainerSessionCompletion(ctx context.Context, id int64, userID string) (bool, error) {
    count, err := r.db.NewSelect().
        Model((*ContainerSessions)(nil)).
        Where("id = ? AND user_id = ? AND status = ?", id, userID, StatusCompleted).
        Count(ctx) 

    if err != nil {
        return false, err
    }
    
    return count > 0, nil
}

func (r *repository) UpdateContainerSessionCompletion(ctx context.Context, id int64, userID string) (bool, error) {
    // Update the container status to "completed"
    result, err := r.db.NewUpdate().
        Model(&ContainerSessions{}).
        Set("status = ?", StatusCompleted).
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
func (r *repository) CheckDeletedContainer(ctx context.Context) (*ContainerAvailability, error) {
    var container ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        Where("status = ?", StatusDeleted).
        Limit(1).
        Scan(ctx)
    if err != nil {
        return nil, err
    }
    return &container, nil
}





// SaveExcalidrawSessionData saves the session data to the database.
func (r *repository) SaveExcalidrawSessionData(ctx context.Context, sessionData *ExcalidrawSessionData) (int64 , error)  {
    return insertModel(ctx, r.db, sessionData, r.vld)
}

// FindContainerSessionByUserID finds ContainerSession by UserID with relation.
func (r *repository) FindContainerSessionByUserID(ctx context.Context, userID string) (*ContainerSessions, error) {
    var session ContainerSessions
    err := r.db.NewSelect().Model(&session).
        Where("cs.user_id = ?", userID).
        Relation("ExcalidrawSessionData"). // Include the related ExcalidrawSessionData
        Scan(ctx)

    if errors.Is(err, sql.ErrNoRows) {
        return nil, nil
    } 
    if err != nil {
        return nil, err
    }

    return &session, nil
}

// UpdateExcalidrawSessionData updates the ExcalidrawSessionData.
func (r *repository) UpdateExcalidrawSessionData(ctx context.Context, data *ExcalidrawSessionData) (int64, error) {
 
        rows, err := UpdateModel(ctx, r.db, data, r.vld)
        if err != nil {
                return 0, fmt.Errorf("failed to update excalidraw session data: %w", err)
        }
        return rows, nil
}

// UpdateModel is a generic function to update a model in the database
func UpdateModel[T any](ctx context.Context, db *bun.DB, model *T, vld Validator) (int64, error) {
	if vld != nil {
		if err := vld.Struct(model); err != nil {
			return 0, fmt.Errorf("validation failed for %T: %w", model, err)
		}
	}
	
	result, err := db.NewUpdate().Model(model).WherePK().Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to update %T: %w", model, err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return 0, fmt.Errorf("failed to get affected rows for %T: %w", model, err)
	}
	
	return rows, nil
}

