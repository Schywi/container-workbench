package models

import (
	"github.com/uptrace/bun"
)


type UserCards struct {
	bun.BaseModel `bun:"table:user_cards,alias:uc"`

	ID         int64   `bun:"id,pk,autoincrement"`
	UserID     int64   `bun:"user_id,pk"`
	SkinID 	   int64   `bun:"skin_id,pk"`
	// if true the card has at least one review registry and review date
	// if false the card does not have a review object and review date
	HasReview  bool      `bun:"has_review"`

	User *User  `bun:"rel:belongs-to,join:user_id=id"`
	Skin *Skins `bun:"rel:belongs-to,join:skin_id=id"`
}

type UserMission struct {
	bun.BaseModel `bun:"table:user_mission,alias:um"`

	ID            int64   `bun:"id,pk,autoincrement"`
	UserID        int64   `bun:"user_id,pk"`
	MissionID     int64   `bun:"mission_id,pk"`
	// if true the card has at least one review registry and review date
	// if false the card does not have a review object and review date
	HasReview  bool      `bun:"has_review"`
  
	User    *User       `bun:"rel:belongs-to,join:user_id=id"`
	Mission *Mission 	`bun:"rel:belongs-to,join:mission_id=id"`
}



// Skins struct
type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID        	int64   `bun:"id,pk,autoincrement"`
	DeckID    	int64   `bun:"deck_id,pk"`
    Name       string  	 `bun:"name"`
	// Is the cards associated to a user, can be from purchases or rewards
	Deck      []*UserCards  `bun:"rel:has-many,join:id=user_id"`
	Review    []*Review     `bun:"rel:has-many,join:id=user_id"`
	Session   []*Session    `bun:"rel:has-many,join:id=user_id"`
}

