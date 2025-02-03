package models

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
}


// Need to update and create the bun orm relation with ContainerAvailability
type ContainerSessions struct {
    bun.BaseModel `bun:"table:container_sessions,alias:cs"`
    ID            int64  `bun:"id,pk,autoincrement"`
    ContainerID   string  `bun:"container_id,notnull"` // Foreign key to ContainerAvailability
    UserID        int64  `bun:"user_id,notnull"` // User who booked the session
    StartTime     time.Time `bun:"start_time,notnull"`
    EndTime       time.Time `bun:"end_time,notnull"`
    Status        string `bun:"status,notnull"`
    CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
 
}