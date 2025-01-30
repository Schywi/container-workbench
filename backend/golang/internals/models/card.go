package models

import (
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/uptrace/bun"
)

type SkinIDs struct {
    IDs []int64
    Exists map[int64]bool
	New []int64
	Images []string
}

func Initialize() *SkinIDs {
	return &SkinIDs{
		Exists: make(map[int64]bool),
		IDs:    make([]int64, 0),
		New:  make([]int64, 0),
	}
}



func (s *SkinIDs) AddID(id int64) {
	log.Info().Interface("exist", !s.Exists[id]).Msg("AddID")
	if !s.Exists[id] {
		s.IDs = append(s.IDs, id)
		s.Exists[id] = true
	}
}

func AddSkinIfNotExist[T any](holder *SkinIDs, entities []T, getID func(T) int64) error {
	log.Info().Interface("holder", holder).Interface("entities", entities).Msg("AddSkinIfNotExist")
	if(holder ==nil) {
		return fmt.Errorf("Unable to populate SkinIDs struct")
	}

	for _, entity := range entities {
		id := getID(entity)
		switch any(entity).(type) {
		case UserMission:
			log.Info().Msg("AddSkinIfNotExist:case-> usermission")
			holder.AddID(id)
			holder.New = append(holder.New, id)
		case UserCards:
			log.Info().Msg("AddSkinIfNotExist:case-> usercards")
			holder.AddID(id)
			holder.New = append(holder.New, id)
		default:
			log.Info().Interface("holder", holder).Msg("AddSkinIfNotExist:case-> default")
			holder.AddID(id)
		}
	}
	log.Info().Msg("AddSkinIfNotExist output")
			
	return nil
}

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
	Rarity string    `bun:"rarity"`

	Card     *Card 	`bun:"rel:belongs-to,join:card_id=id"`
	Review   []*Review `bun:"rel:has-many,join:id=entity_id"`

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
    CreatedAt  time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`

    Quotes     []*Quotes  `bun:"rel:has-many,join:id=card_id"`
    Skins      []*Skins   `bun:"rel:has-many,join:id=card_id"`
	//Review     []*Review `bun:"rel:has-many,join:id=entity_id,join:type=entity_type,polymorphic"`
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