package infra

import (
	"log"
	 "github.com/google/uuid"
    "go_fullstack/internals/models"
    "context"
)

func  GetCardByID(id uuid.UUID) (*models.Card, error) {
    card := &models.Card{}
	res := Db.NewSelect().Model(&card).Where("id = ?", id).Scan(context.Background(), &card)
	log.Print("GetCardByID-output", res)
    return card, nil
}

func  GetAllCards(id uuid.UUID) ([]models.Card, error) {
	cards := make([]models.Card, 0)
	res := Db.NewSelect().Model(&cards).Relation("Quotes").Relation("Skins").Scan(context.Background())
	log.Print("GetAllCards-output", res)
    return cards, nil
}