package models

import (
	"github.com/uptrace/bun"
)


type UserCards struct {
	bun.BaseModel `bun:"table:user_cards,alias:uc"`

	ID         int64   `bun:"id,pk,autoincrement"`
	CardID     int64   `bun:"card_id,pk"`
	UserID     int64   `bun:"user_id,pk"`
	SkinID 	   int64   `bun:"skin_id,pk"`
	// if true the card has at least one review registry and review date
	// if false the card does not have a review object and review date
	HasReview  bool      `bun:"has_review"`

	User *User  `bun:"rel:belongs-to,join:user_id=id"`
	Card *Card 	`bun:"rel:belongs-to,join:card_id=id"`
	Skin *Skins `bun:"rel:belongs-to,join:skin_id=id"`

}



// Skins struct
type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID        	int64   `bun:"id,pk,autoincrement"`
	DeckID    	int64   `bun:"deck_id,pk"`
    Name       string  	 `bun:"name"`
	// Is the cards associated to a user, can be from purchases or rewards
	// could use bun many to many
	Deck      []*UserCards  `bun:"m2m:user_cards,join:User=Card,join:Card=Skins"` //`bun:"rel:has-many,join:id=user_id"`
	Review    []*Review     `bun:"rel:has-many,join:id=user_id"`
	Session   []*Session    `bun:"rel:has-many,join:id=user_id"`
}

