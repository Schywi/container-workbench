package services

import (
    "fmt"
	"context"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/models"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/enums"
)

type MissionService interface {

}

type MissionServiceImpl struct {
	userID      int64
	repos       infra.Repositories
}
 
func NewMissionServiceImpl(repos infra.Repositories, userID int64) *MissionServiceImpl {
	return &MissionServiceImpl{
		userID: userID,
		repos: repos,
	}
}

const (
	mLimit = 1
	mKey = enums.MissionEntity
	rdKey = enums.RewardEntity
)

// Fetch if there is any missions to be reviewed today
// If there is not fetch from UserMission based on HasReview as false
// Based on review EntityID or usermission MissionID fetch the mission data
func (m *MissionServiceImpl) GetMissionsForToday(ctx context.Context) (*models.Mission, error){
	log.Info().Msg("GetMissionsForToday")
	toCache := models.Initialize()
	log.Info().Interface("InitializedToCache", toCache).Msg("GetMissionsForToday")
	entityType := enums.MissionEntity
	userID := m.userID
	 

	reviews, err := m.repos.Review.FetchTodayReviews(userID, entityType)
	log.Info().Interface("FetchTodayReviews",reviews)
	if err != nil {
		return nil,fmt.Errorf(enums.UnableToFetchTodayCardReviews + "%w", err)
	}
	getReviewID := func(review models.Review) int64 {
		return review.EntityID
	}
	err = models.AddSkinIfNotExist(toCache,reviews, getReviewID)
	if err != nil {
		return nil,err
	}
	err = m.fetchAndProcessNewMissions(len(reviews), toCache)
	if err != nil {
		return nil,err
	}
	
    infra.SetCache(ctx, toCache, mKey)
	log.Info().Interface("FetchMission",toCache.IDs)
	// really need to be an  array?
	mission, err := m.repos.Mission.FetchMission(ctx,mLimit,toCache.IDs)
	
	if err != nil || mission == nil{
		return nil, fmt.Errorf(enums.UnableToFetchMission + "%w", err)
	}

	rewards , err := AppendRewardsFromMission(mission)
	if err != nil {
		return nil, fmt.Errorf(enums.UnableToAppendMissionRewards + "%w", err)
	}
	log.Info().Interface("rewards",rewards).Msg("AppendRewardsFromMission-output")
	infra.SetCache(ctx, rewards, rdKey)
	log.Info().Interface("mission",mission).Msg("GetMissionsForToday-output")
	 
	return mission,nil
}

func AppendRewardsFromMission(mission *models.Mission) ([]*models.Reward, error){
	rewards := make([]*models.Reward, 0, len(mission.Rewards))
	log.Info().Interface("mission",mission).Msg("AppendRewardsFromMission-input")
	for _, missionReward := range mission.Rewards {
		if missionReward.Reward != nil {
			rewards = append(rewards, missionReward.Reward)
		}
	}
	log.Info().Interface("rewards",rewards).Msg("AppendRewardsFromMission-rewards")
	if len(rewards) == 0 {
		return nil , fmt.Errorf("Not able to extract reward array")
	}
	return rewards,nil
}

// Need to check if the toCache is populated/updated
func (m *MissionServiceImpl) fetchAndProcessNewMissions(count int, toCache *models.SkinIDs) (error) {
	log.Info().Interface("fetchAndProcessNewMissions",count)
	if mLimit - count > 0 { 
		uMission, err := m.repos.User.FetchUserMissions(mLimit,  m.userID)
		if len(uMission) == 0  {
			return fmt.Errorf(enums.UnableToFetchUserCards + "%w", err)
		}
		log.Info().Interface("FetchUserMissions",uMission)
	
		getUserMissionID := func(uMission models.UserMission) int64 {
			return uMission.MissionID
		}
	
		err = models.AddSkinIfNotExist(toCache,uMission, getUserMissionID)
		if err != nil {
			return err
		}
		return err
	}
	return nil
}