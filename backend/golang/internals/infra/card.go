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

// need to allow CardId and SKINID
func FetchUserDeckCards(limit int, entityIDs uuid.UUIDs, userID uuid.UUID) ([]models.ReviewEntitiesID ,error){
	deck := make([]models.ReviewEntitiesID,limit)

	err := Db.NewSelect().Model((*models.UserCards)(nil)).
		Where("user_id = ?", userID).
		Where("has_review = ?", models.NoReviews).
		// nao vai funfar , precisa filtar pelo card_id e skinID
		Where("card_id NOT IN (?)", bun.In(entityIDs)).
		Limit(limit).Scan(context.Background())

	if err != nil {
			log.Print("FetchUserDeckCards-error", err, limit, entityIDs,userID)
			return nil, fmt.Errorf("failed fetch UserDeck: %w", err)
	}
	log.Print("FetchUserDeckCards-output", deck)
	return deck, nil
}

func FetchCardsBasedOnReviews(limit int , entityIDs uuid.UUIDs) ([]models.Card, error){
	cards := make([]models.Card,limit)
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

