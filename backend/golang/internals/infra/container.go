package infra

import (
    "context"
    "time"

    "github.com/uptrace/bun"
    "go_fullstack/internals/models"
)


type ContainerRepository struct {
    db *bun.DB
}

func NewContainerRepository(db *bun.DB) *ContainerRepository {
    return &ContainerRepository{db: db}
}

// CheckAvailableContainer checks for a free or available container
func (r *ContainerRepository) CheckAvailableContainer(ctx context.Context) (*models.ContainerAvailability, error) {
    var container models.ContainerAvailability
    err := r.db.NewSelect().
        Model(&container).
        Where("status IN (?, ?)", "free", "available").
        Limit(1).
        Scan(ctx)
    return &container, err
}

// CreateContainer creates a new entry in ContainerAvailability
func (r *ContainerRepository) CreateContainer(ctx context.Context, containerID string) error {
    newContainer := &models.ContainerAvailability{
        Status:      "available",
        ContainerID: containerID,
    }
    _, err := r.db.NewInsert().Model(newContainer).Exec(ctx)
    return err
}

// BookContainer updates the container status and creates a session
func (r *ContainerRepository) BookContainer(ctx context.Context, containerID int64, userID int64, startTime time.Time, endTime time.Time) error {
    // Update container status
    _, err := r.db.NewUpdate().
        Model(&models.ContainerAvailability{ID: containerID, Status: "scheduled"}).
        Where("id = ?", containerID).
        Exec(ctx)

    if err != nil {
        return err
    }

    // Create session
    newSession := &models.ContainerSessions{
        ContainerID: containerID,
        UserID:      userID,
        StartTime:   startTime,
        EndTime:     endTime,
    }

    _, err = r.db.NewInsert().Model(newSession).Exec(ctx)
    return err
}

// CheckOverlap checks for any overlapping bookings
// It depends: we could check for any users who have booked in that time interval
// Or we could see if the user already have booked to that day or time interval
// Here there is not limit on the amount of books that the user can do daily.
func (r *ContainerRepository) CheckOverlap(ctx context.Context, containerID int64, startTime time.Time, endTime time.Time) (bool, error) {
    count,err := r.db.NewSelect().
        Model((*models.ContainerSessions)(nil)).
        Where(
		"container_id = ? AND ((start_time < ? AND end_time > ?) OR (start_time < ? AND end_time > ?))",
		 containerID, endTime, startTime, startTime, endTime).
        Count(ctx)

    return count > 0, err
}