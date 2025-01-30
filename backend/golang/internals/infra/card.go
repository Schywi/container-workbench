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
    FetchUserDeckCards(limit int, userID int64, skinIDs []int64) ([]models.UserCards, error) 
    FetchSkins(limit int, subEntityIDs []int64) ([]models.Skins, error)
	FetchQuotes(limit int, cardID int64) (models.Quotes, error) 
	FetchSkinsByRarity(limit int, ratities []string) ([]models.Skins, error)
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


func (c *CardRepositoryImpl) FetchUserDeckCards(limit int, userID int64, skinIDs []int64) ([]models.UserCards, error) {
	log.Debug().Int("limit", limit).Interface("skinIDs", skinIDs).Msg("FetchUserDeckCards-input")
	deck := make([]models.UserCards, limit)
	if Db == nil {
		return nil, fmt.Errorf("database connection is not initialized")
	}

	err := Db.NewSelect().
		Model(&deck).
		Column("skin_id").
		Where("user_id = ?", userID).
		Where("has_review = ?", enums.NoReviews).
		Where("skin_id IN (?)", bun.In(skinIDs)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		return nil, fmt.Errorf("failed to fetch UserDeck: %w", err)
	}

	log.Info().Interface("deck", deck).Msg("FetchUserDeckCards-output")
	return deck, nil
}


func (c *CardRepositoryImpl) FetchSkinsByRarity(limit int, ratities []string) ([]models.Skins, error) {
	skins := make([]models.Skins, limit)
	if len(ratities) == 0 {
		return nil,fmt.Errorf("Invalid rarities input")
	}
	err := Db.NewSelect().
		Model(&skins).
		Where("rarity IN (?)", bun.In(ratities)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		log.Error().Err(err).Int("limit", limit).Msg("FetchCardsBasedOnReviews")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	log.Info().Int("limit", limit).Interface("skins", skins).Msg("FetchCardsBasedOnReviews-output")
	return skins, nil
}

func (c *CardRepositoryImpl) FetchSkins(limit int, entityIDs []int64) ([]models.Skins, error) {
	log.Debug().Int("limit", limit).Interface("entityIDs", entityIDs).Msg("FetchCardsBasedOnReviews-input")

	skins := make([]models.Skins, limit)
	err := Db.NewSelect().
		Model(&skins).
		Column("card_id","image_link", "id", "name").
		Where("id IN (?)", bun.In(entityIDs)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		log.Error().Err(err).Int("limit", limit).Msg("FetchCardsBasedOnReviews")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	log.Info().Interface("skins", skins).Msg("FetchCardsBasedOnReviews-output")
	return skins, nil
}



func (c *CardRepositoryImpl) FetchQuotes(limit int, cardID int64) (models.Quotes, error) {
	log.Info().Int64("cardID", cardID).Msg("FetchQuotes")
	quotes := []models.Quotes{}
	err := Db.NewSelect().
		Model(&quotes).
		Where("q.card_id = ?", cardID).
		Scan(context.Background())
	log.Info().Err(err).Interface("quotes", quotes).Msg("FetchQuotes-output")
	if err != nil {
		return models.Quotes{}, fmt.Errorf("failed to Fetch Quotes : %w", err)
	}
	
	return models.Quotes{}, nil
}

