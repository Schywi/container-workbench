package models

import (
	"go_fullstack/internals/dto"
	"time"

	"github.com/uptrace/bun"
)



type Session struct {
    bun.BaseModel `bun:"table:sessions,alias:s"`

    ID          int64     `bun:"id,pk,autoincrement"`
    UserID      int64     `bun:"user_id" validate:"required"`
    
   // Rewards     []int64   `bun:"rewards,array" validate:"dive,omitempty,required,gt=0"`
    Difficulty  string     `bun:"difficulty" validate:"required,oneof=easy medium hard"`      
    CreatedAt   time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
   // Entities    []int64   `bun:"entities,array" validate:"dive,omitempty,required,gt=0"` 
    
    User        *User     `bun:"rel:belongs-to,join:user_id=id"`
}

 

type SessionRewards struct {
    bun.BaseModel `bun:"table:session_rewards,alias:sr"`

	ID         int64  `bun:"id,pk,autoincrement"`          // Primary key with auto-increment
	SessionID  int64  `bun:"session_id,pk" validate:"required"`  
	RewardID   int64  `bun:"reward_id,pk" validate:"required"`  
	EntityID   int64  `bun:"entity_id,notnull" validate:"required"`   
	EntityType string `bun:"entity_type,notnull" validate:"required,oneof=skins quotes musics"` // Entity type, must be one of the specified values
	Url        string `bun:"url,notnull" validate:"required"` // URL of the reward, not null
    UserID      int64     `bun:"user_id,pk" validate:"required"`

    Session        *Session     `bun:"rel:belongs-to,join:session_id=id"`
    Reward         *Reward     `bun:"rel:belongs-to,join:reward_id=id"`
    User           *User     `bun:"rel:belongs-to,join:user_id=id"`
}



// Need to add validation on fields
type ContainerAvailability struct {
    bun.BaseModel `bun:"table:container_availability,alias:ca"`
    ID            int64     `bun:"id,pk,autoincrement"`
    Status        string    `bun:"status,notnull"` // e.g., "free", "available", "scheduled"
    ContainerID   string    `bun:"container_id,notnull"`
    CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// Need to add validation on fields
type ContainerSessions struct {
    bun.BaseModel `bun:"table:container_sessions,alias:cs"`
    ID            int64     `bun:"id,pk,autoincrement"`
    ContainerID   int64     `bun:"container_id,notnull"` // Foreign key to ContainerAvailability
    UserID        int64     `bun:"user_id,notnull"`
    StartTime     time.Time `bun:"start_time,notnull"`
    EndTime       time.Time `bun:"end_time,notnull"`
}

func NewSessionRewardsStruct(rewardID int64 , entityID int64 , entityType string , url string, userID int64 , sessionID int64) SessionRewards {
    return SessionRewards{
        RewardID: rewardID,
        EntityID: entityID,
        EntityType: entityType,
        Url: url,
        UserID: userID,
        SessionID: sessionID,
    }
}


func InstantiateSessionStruct(s dto.Session) Session {
    return Session{
        UserID:     s.UserID,
        Difficulty: s.Difficulty,
    }
}
 

 