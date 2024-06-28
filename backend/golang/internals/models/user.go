package models

import (
    "github.com/google/uuid"
	"github.com/uptrace/bun"
)


type UserCards struct {
	bun.BaseModel `bun:"table:usercards,alias:uc"`

	ID         uuid.UUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	CardID     uuid.UUID `bun:"card_id,pk,type:uuid"`
	UserID     uuid.UUID `bun:"user_id,pk,type:uuid"`
	SkinID 	   uuid.UUID `bun:"skin_id,pk,type:uuid"`
	// if true the card has at least one review registry and review date
	// if false the card does not have a review object and review date
	HasReview  bool      `bun:"has_review"`
}


type HasReview bool

const (
    HasReviews    HasReview = true
	NoReviews     HasReview = false
)



// Skins struct
type User struct {
	bun.BaseModel `bun:"table:user,alias:u"`

	ID         uuid.UUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	DeckID     uuid.UUID `bun:"deck_id,pk,type:uuid"`
    Name       string  	 `bun:"name"`
	// Is the cards associated to a user, can be from purchases or rewards
	Deck      []UserCards `bun:"rel:belongs-to,join:id=user_id"`
}

