package models

import (
    "github.com/google/uuid"
    "time"
	"github.com/uptrace/bun"
)

// Skins struct
type Skins struct {
	bun.BaseModel `bun:"table:skins,alias:s"`
	CardID     uuid.UUID `bun:"card_id,pk,type:uuid"`
    ID         uuid.UUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
    ImageLink  string    `bun:"image_link"`
    FlavorText string    `bun:"flavor_text"`
	RiotId     int    `bun:""`
	Name   string    `bun:"name"`
    Title  string    `bun:"title"`
	IsNew  bool      `bun:"is_new"`
}

// Quotes struct
type Quotes struct {
	bun.BaseModel `bun:"table:quotes,alias:q"`
	CardID   uuid.UUID `bun:"card_id,pk,type:uuid"`
    ID       uuid.UUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()"` // `bun:"id,pk,autoincrement"` not work with sqlite
    Type     []string `bun:"type,array"`
    Audio    string   `bun:"audio"`
    Sentence string   `bun:"sentence"`
}



// Card struct
type Card struct {
	bun.BaseModel `bun:"table:cards,alias:c"`
    ID         uuid.UUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
    Name       string    `bun:"name"`
    Title      string    `bun:"title"`
    Categories []string  `bun:"categories,array"`
    CreatedAt  time.Time `bun:",nullzero,notnull,default:current_timestamp"`
    Quotes     []Quotes  `bun:"rel:belongs-to,join:id=card_id"`
    Skins      []Skins   `bun:"rel:belongs-to,join:id=card_id"`
}


func compositeKey(entityID, subEntityID uuid.UUID) string {
	return entityID.String() + ":" + subEntityID.String()
}

func FilterCardsNotInDeck(cards []ReviewEntitiesID, deck []ReviewEntitiesID) []uuid.UUID {
	var filteredCards []uuid.UUID

	// Create a map to store composite keys for fast lookup
	deckMap := make(map[string]bool)
	for _, d := range deck {
		key := compositeKey(d.EntityID, d.SubEntityID)
		deckMap[key] = true
	}

	// Iterate over cards and check if composite key exists in deckMap
	for _, c := range cards {
		key := compositeKey(c.EntityID, c.SubEntityID)
		if !deckMap[key] {
			filteredCards = append(filteredCards, c.EntityID)
		}
	}

	return filteredCards
}