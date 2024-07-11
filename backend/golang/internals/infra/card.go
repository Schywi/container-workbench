package infra

import (
	"fmt"
    "context"

	"github.com/uptrace/bun"
	"github.com/rs/zerolog/log"

	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
)

type CardRepository interface {
    FetchUserDeckCards(limit int, entityIDs []int64, userID int64, subEntityIDs []int64) (models.ReviewEntitiesIDs, error) 
    FetchCardsBasedOnReviews(limit int, entityIDs []int64, subEntityIDs []int64) ([]models.Card, error)
}

type CardRepositoryImpl struct {}

func GetCardByID(id int64) (*models.Card, error) {
    card := &models.Card{}
	res := Db.NewSelect().Model(&card).Where("id = ?", id).Scan(context.Background(), &card)
	log.Print("GetCardByID-output", res)
    return card, nil
}

func GetAllCards(limit int) ([]models.Card, error) {
	cards := make([]models.Card, 0)
	res := Db.NewSelect().Model(&cards).Relation("Quotes").Relation("Skins").Limit(limit).Scan(context.Background())
	log.Print("GetAllCards-output", res)
    return cards, nil
}


func (c *CardRepositoryImpl) FetchUserDeckCards(limit int, entityIDs []int64, userID int64, subEntityIDs []int64) (models.ReviewEntitiesIDs, error) {
	log.Debug().Int("limit", limit).
		Interface("entityIDs", entityIDs).
		Int64("userID", userID).
		Interface("subEntityIDs", subEntityIDs).
		Msg("FetchUserDeckCards-input")

	deck := make([]models.UserCards, limit)
	if Db == nil {
		log.Error().
			Int("limit", limit).
			Interface("entityIDs", entityIDs).
			Msg("database connection is not initialized")
		return models.ReviewEntitiesIDs{}, fmt.Errorf("database connection is not initialized")
	}

	err := Db.NewSelect().
		Model(&deck).
		Column("card_id", "skin_id").
		Where("user_id = ?", userID).
		Where("has_review = ?", enums.NoReviews).
		Where("card_id IN (?)", bun.In(entityIDs)).
		Where("skin_id IN (?)", bun.In(subEntityIDs)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		log.Error().
			Err(err).
			Int("limit", limit).
			Interface("entityIDs", entityIDs).
			Msg("FetchUserDeckCards")
		return models.ReviewEntitiesIDs{}, fmt.Errorf("failed to fetch UserDeck: %w", err)
	}

	var reviewEntitiesIDs models.ReviewEntitiesIDs
	for _, card := range deck {
		reviewEntitiesIDs.EntityIDs = append(reviewEntitiesIDs.EntityIDs, card.CardID)
		reviewEntitiesIDs.SubEntityIDs = append(reviewEntitiesIDs.SubEntityIDs, card.SkinID)
	}
	reviewEntitiesIDs.UserCards = deck

	log.Info().
		Int("limit", limit).
		Interface("deck", deck).
		Interface("reviewEntitiesIDs", reviewEntitiesIDs).
		Msg("FetchUserDeckCards-output")
	return reviewEntitiesIDs, nil
}


func (c *CardRepositoryImpl) FetchCardsBasedOnReviews(limit int, entityIDs []int64, subEntityIDs []int64) ([]models.Card, error) {
	log.Debug().
		Int("limit", limit).
		Interface("entityIDs", entityIDs).
		Interface("subEntityIDs", subEntityIDs).
		Msg("FetchCardsBasedOnReviews-input")

	cards := make([]models.Card, limit)
	err := Db.NewSelect().
		Model(&cards).
		Relation("Quotes").
		Relation("Skins", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("s.id IN (?)", bun.In(subEntityIDs))
		}).
		Where("id IN (?)", bun.In(entityIDs)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		log.Error().
			Err(err).
			Int("limit", limit).
			Interface("entityIDs", entityIDs).
			Msg("FetchCardsBasedOnReviews")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	log.Info().
		Int("limit", limit).
		Interface("cards", cards).
		Msg("FetchCardsBasedOnReviews-output")
	return cards, nil
}

