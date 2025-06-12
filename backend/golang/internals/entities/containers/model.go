package containers

import (
	"time"

	"github.com/uptrace/bun"
)
 
type ContainerAvailability struct {
    bun.BaseModel `bun:"table:container_availability,alias:ca"`
    ID            int64  `bun:"id,pk,autoincrement"`
    ServiceURL    string `bun:"service_url,notnull"`
    Status        string `bun:"status,notnull"` // e.g., "free", "available", "scheduled"
    ContainerID   string `bun:"container_id,notnull"` // Unique identifier for the container
    CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`

    ContainerSessions []*ContainerSessions `bun:"rel:has-many,join:container_id=container_id"`
}



// Need to update and create the bun orm relation with ContainerAvailability
type ContainerSessions struct {
    bun.BaseModel `bun:"table:container_sessions,alias:cs"`
    ID            int64  `bun:"id,pk,autoincrement"`
    ContainerID   string  `bun:"container_id,notnull"` // Foreign key to ContainerAvailability
    UserID        string  `bun:"user_id,notnull"` // User who booked the session
    StartTime     time.Time `bun:"start_time,notnull"`
    EndTime       time.Time `bun:"end_time,notnull"`
    Status        string `bun:"status,notnull"`
    CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`

 
       // Foreign key relationship
    ContainerAvailability *ContainerAvailability `bun:"rel:belongs-to,join:container_id=container_id"`   
    ExcalidrawSessionData *ExcalidrawSessionData `bun:"rel:has-one,join:user_id=user_id,join:id=container_session_id"`
}
 
// GetID returns the model's primary key.
func (e *ContainerSessions) GetID() int64 {
    return e.ID
}


 
// ExcalidrawSessionData represents the session data stored in the database.
type ExcalidrawSessionData struct {
    bun.BaseModel        `bun:"table:excalidraw_session_data,alias:esd"`
    ID                   int64  `bun:"id,pk,autoincrement"`
    UserID               string  `bun:"user_id,notnull"`
    ContainerSessionID   int64  `bun:"container_session_id,notnull"`
    ImageUrl             string `bun:"image_url"` // Optional
    Elements             string `bun:"elements,notnull"` // JSON encoded as string (queryable)
    State                string `bun:"state,notnull"`    // JSON encoded as string (queryable)

 
    ContainerSession *ContainerSessions `bun:"rel:belongs-to,join:user_id=user_id,join:container_session_id=id"`
}

// GetID returns the model's primary key.
func (e *ExcalidrawSessionData) GetID() int64 {
    return e.ID
}