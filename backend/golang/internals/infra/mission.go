package infra

import (
	"fmt"
    "context"

	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"

	"go_fullstack/internals/models"
)

type MissionRepository interface {
	FetchMission(ctx context.Context,limit int, entityIDs []int64) ([]models.Mission, error)
}

type MissionRepositoryImpl struct {}


func (c *MissionRepositoryImpl) FetchMission(ctx context.Context,limit int, entityIDs []int64) ([]models.Mission, error) {
	log.Debug().Int("limit", limit).Interface("entityID", entityIDs).Msg("FetchCardsBasedOnReviews-input")

	uMission := make([]models.Mission, limit)
	err := Db.NewSelect().
		Model(&uMission).
		Join("JOIN rewards r ON r.id = ANY(m.rewards)").
		Where("m.id IN (?)", bun.In(entityIDs)).
		Group("m.id").
		Limit(limit).
		Scan(ctx)

	if err != nil {
		log.Error().Err(err).Int("limit", limit).Msg("FetchCardsBasedOnReviews")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	 
	return uMission, nil
}

// Could be separated in the Rewards file
func (c *MissionRepositoryImpl) FetchRewards(ctx context.Context,limit int, entityIDs []int64) ([]models.Reward, error) {
	log.Debug().Int("limit", limit).Interface("entityID", entityIDs).Msg("FetchCardsBasedOnReviews-input")

	reward := make([]models.Reward, limit)
	err := Db.NewSelect().
		Model(&reward).
		Where("id IN (?)", bun.In(entityIDs)).
		Limit(limit).
		Scan(ctx)

	if err != nil {
		log.Error().Err(err).Int("limit", limit).Msg("FetchCardsBasedOnReviews")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	 
	return reward, nil
}



