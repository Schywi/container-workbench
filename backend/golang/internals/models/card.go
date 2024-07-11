package models

import (
    "time"
	
	"github.com/uptrace/bun"
)

// Skins struct
type Skins struct {
	bun.BaseModel `bun:"table:skins,alias:s"`
	CardID     int64   `bun:"card_id,pk"`
    ID         int64   `bun:"id,pk,autoincrement"`
    ImageLink  string    `bun:"image_link"`
    FlavorText string    `bun:"flavor_text"`
	RiotId     int    `bun:""`
	Name   string    `bun:"name"`
    Title  string    `bun:"title"`
	IsNew  bool      `bun:"is_new"`

	Card     *Card 	`bun:"rel:belongs-to,join:card_id=id"`
	Review   []*Review `bun:"rel:has-many,join:id=sub_entity_id,join:card_id=entity_id"`

}

// Quotes struct
type Quotes struct {
	bun.BaseModel  `bun:"table:quotes,alias:q"`
	CardID   int64 `bun:"card_id,pk"`
    ID       int64 `bun:"id,pk,autoincrement"` // `bun:"id,pk,autoincrement"` not work with sqlite
    Type     []string `bun:"type,array"`
    Audio    string   `bun:"audio"`
    Sentence string   `bun:"sentence"`

	Card     *Card `bun:"rel:belongs-to,join:card_id=id"`
}


// Card struct
type Card struct {
	bun.BaseModel `bun:"table:cards,alias:c"`  
    ID         int64 	 `bun:"id,pk,autoincrement"`
    Name       string    `bun:"name"`
    Title      string    `bun:"title"`
    Categories []string  `bun:"categories,array"`
    CreatedAt  time.Time `bun:",nullzero,notnull,default:current_timestamp"`

    Quotes     []*Quotes  `bun:"rel:has-many,join:id=card_id"`
    Skins      []*Skins   `bun:"rel:has-many,join:id=card_id"`
	Review     []*Review `bun:"rel:has-many,join:id=entity_id,join:type=entity_type,polymorphic"`
}


func compositeKey(entityID, subEntityID int64) string {
	return string(entityID) + ":" + string(subEntityID)
}

func FilterCardsNotInDeck(cards []ReviewEntitiesID, deck []ReviewEntitiesID) []int64 {
	var filteredCards []int64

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