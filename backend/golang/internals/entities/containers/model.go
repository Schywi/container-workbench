package containers

import (
	"time"

	"github.com/uptrace/bun"
)

type Availability struct {
	bun.BaseModel `bun:"table:container_availability,alias:ca"`
	ID            int64     `bun:"id,pk,autoincrement"`
	ServiceURL    string    `bun:"service_url,notnull"`
	Status        string    `bun:"status,notnull"`
	ContainerID   string    `bun:"container_id,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`

	Sessions []*Session `bun:"rel:has-many,join:container_id=container_id"`
}

type Session struct {
	bun.BaseModel `bun:"table:container_sessions,alias:cs"`
	ID            int64     `bun:"id,pk,autoincrement"`
	ContainerID   string    `bun:"container_id,notnull"`
	SessionID     string    `bun:"user_id,notnull"`
	StartTime     time.Time `bun:"start_time,notnull"`
	EndTime       time.Time `bun:"end_time,notnull"`
	Status        string    `bun:"status,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`

	Availability *Availability `bun:"rel:belongs-to,join:container_id=container_id"`
	Data         *SessionData  `bun:"rel:has-one,join:user_id=user_id,join:id=container_session_id"`
}

func (e *Session) GetID() int64 {
	return e.ID
}

type SessionData struct {
	bun.BaseModel      `bun:"table:container_session_data,alias:csd"`
	ID                 int64  `bun:"id,pk,autoincrement"`
	SessionID          string `bun:"user_id,notnull"`
	ContainerSessionID int64  `bun:"container_session_id,notnull"`
	ImageURL           string `bun:"image_url"`
	Elements           string `bun:"elements,notnull"`
	State              string `bun:"state,notnull"`

	Session *Session `bun:"rel:belongs-to,join:user_id=user_id,join:container_session_id=id"`
}

func (e *SessionData) GetID() int64 {
	return e.ID
}
