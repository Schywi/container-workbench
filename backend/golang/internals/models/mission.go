package models

import (
	"time"

	"github.com/uptrace/bun"
)



type Mission struct {
	bun.BaseModel `bun:"table:missions,alias:m"`

	ID        int64     `bun:"id,pk,autoincrement"`
	VideoUrl  string    `bun:"video_url"         validate:"omitempty,url"`
	Name      string    `bun:"name,notnull"      validate:"required,min=1"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp" validate:"required"`
	
	
	Rewards   []*MissionReward `bun:"rel:has-many,join:id=mission_id"  validate:"required"`
}

type MissionReward struct {
    bun.BaseModel `bun:"table:mission_rewards,alias:mr"`

	ID        int64  `bun:"id,pk,autoincrement"`
	
    MissionID int64 `bun:"mission_id,pk"   validate:"required"`
    RewardID  int64 `bun:"reward_id,pk"    validate:"required"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	

	Mission   *Mission `bun:"rel:belongs-to,join:mission_id=id"`
    Reward    *Reward `bun:"rel:belongs-to,join:reward_id=id"`   
} 

type Reward struct {
	bun.BaseModel `bun:"table:rewards,alias:r"`

	ID       int64  `bun:"id,pk,autoincrement"`
	Type     string `bun:"type,notnull"      validate:"required,oneof=skins quotes musics"`
	Rarity   string `bun:"rarity,notnull"    validate:"required,min=1"`
	Quantity int    `bun:"quantity,notnull"  validate:"required,min=1"`
	ImageUrl string `bun:"image_url"         validate:"omitempty,url"`

	//Missions []*Mission `bun:"m2m:mission_rewards,join:Reward=Mission"`
}


