package infra

import (
	"fmt"
    "context"

	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"

	"go_fullstack/internals/models"
)

type MissionRepository interface {
	FetchMission(ctx context.Context,limit int, entityIDs []int64) (*models.Mission, error)
}

type MissionRepositoryImpl struct {}


// Could fetch multiple missions
func (c *MissionRepositoryImpl) FetchMission(ctx context.Context,limit int, entityIDs []int64) (*models.Mission, error) {
	log.Debug().Int("limit", limit).Interface("entityID", entityIDs).Msg("FetchMission-input")


	uMission := make([]*models.Mission, limit)
	mRewards :=  make([]*models.MissionReward, limit)
	err := Db.NewSelect().
		Model(&uMission).
		Where("m.id IN (?)", bun.In(entityIDs)).
		Limit(limit).
		Scan(ctx)
	if err != nil  || len(uMission) == 0{
			log.Error().Err(err).Int("limit", limit).Msg("FetchMission")
			return nil, fmt.Errorf("failed to fetch mission : %w", err)
	}

	err1 := Db.NewSelect().Model(&mRewards).Relation("Reward"). Where("mr.mission_id IN (?)", bun.In(entityIDs)).
			Limit(limit).Scan(ctx)
		
	if err != nil  || len(mRewards) == 0 { 
			log.Error().Err(err).Int("limit", limit).Msg("FetchMission")
			return nil, fmt.Errorf("failed to fetch mission : %w", err)
	}
	log.Info().Interface("testMissionReward",mRewards).Err(err1).Int("limit", limit).Msg("FetchMission")
	log.Info().Interface("uMission", uMission)
	
	mission := uMission[0]
	mission.Rewards = mRewards
	return mission, nil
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



