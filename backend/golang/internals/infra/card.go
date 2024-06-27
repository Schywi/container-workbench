package infra

import (
	"log"
	 "github.com/google/uuid"
    "go_fullstack/internals/models"
	"github.com/uptrace/bun"
	"fmt"
    "context"
)

func  GetCardByID(id uuid.UUID) (*models.Card, error) {
    card := &models.Card{}
	res := Db.NewSelect().Model(&card).Where("id = ?", id).Scan(context.Background(), &card)
	log.Print("GetCardByID-output", res)
    return card, nil
}

func  GetAllCards(limit int) ([]models.Card, error) {
	cards := make([]models.Card, 0)
	res := Db.NewSelect().Model(&cards).Relation("Quotes").Relation("Skins").Limit(limit).Scan(context.Background())
	log.Print("GetAllCards-output", res)
    return cards, nil
}

func FetchCardsBasedOnReviews(limit int , entityIDs uuid.UUIDs) ([]models.Card, error){
	cards := make([]models.Card,0)
	err := Db.NewSelect().Model(&cards).
	Relation("Quotes").Relation("Skins").
	Where("id IN (?)", bun.In(entityIDs)).
	Limit(limit).Scan(context.Background())

	if err != nil {
		log.Print("FetchTodayCardReviews-output", err, limit, entityIDs, cards)
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	return cards, nil
}

