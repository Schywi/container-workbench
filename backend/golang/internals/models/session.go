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
    
    Rewards     []*SessionRewards   `bun:"rewards,array" validate:"dive,omitempty,required"`
    Difficulty  string       `bun:"difficulty" validate:"required,oneof=easy medium hard"`      
    CreatedAt   time.Time `bun:",nullzero,notnull,default:current_timestamp"`
    Entities    []*SessionEntities `bun:"entities,array" validate:"dive,omitempty,required,gt=0"` 
    
    User        *User     `bun:"rel:belongs-to,join:user_id=id"`
}

type SessionEntities struct {
    IDs []int64 `validate:"dive,omitempty,required,gt=0"`
    Type string `validate:"required"`
}

type SessionRewards struct {
	RewardID  int64    `validate:"required"`
	EntityID  int64    `validate:"required"`
	EntityType string  `validate:"required,oneof=skins quotes musics"`
    Url        string  `validate:"required"`
}


func NewSessionRewardsStruct(rewardID int64 , entityID int64 , entityType string , url string) *SessionRewards {
    return &SessionRewards{
        RewardID: rewardID,
        EntityID: entityID,
        EntityType: entityType,
        Url: url,
    }
}


func InstantiateSessionStruct(s dto.Session) Session {
    return Session{
        UserID:     s.UserID,
        Difficulty: s.Difficulty,
    }
}
 

 