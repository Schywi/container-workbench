package models

import (
	"time"

	"github.com/uptrace/bun"
)



type Mission struct {
	bun.BaseModel `bun:"table:missions,alias:m"`

	ID        int64     `bun:"id,pk,autoincrement" validate:"required"`
	VideoUrl  string    `bun:"video_url"         validate:"omitempty,url"`
	Name      string    `bun:"name,notnull"      validate:"required,min=1"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp" validate:"required"`
	Rewards   []int64   `bun:"rewards,array"     validate:"dive,min=1"` // Assuming rewards is stored as an array of IDs
}

type Reward struct {
	bun.BaseModel `bun:"table:rewards,alias:r"`

	ID       int64  `bun:"id,pk,autoincrement" validate:"required"`
	Type     string `bun:"type,notnull"      validate:"required,oneof=skins quotes musics"`
	Rarity   string `bun:"rarity,notnull"    validate:"required,min=1"`
	Quantity int    `bun:"quantity,notnull"  validate:"required,min=1"`
	ImageUrl string `bun:"image_url"         validate:"omitempty,url"`
}


