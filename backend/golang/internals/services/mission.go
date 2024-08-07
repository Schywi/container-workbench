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
func (m *MissionServiceImpl) GetMissionsForToday(ctx context.Context) (models.Mission, error){
	log.Info().Msg("GetMissionsForToday")
	toCache := models.Initialize()
	log.Info().Interface("InitializedToCache", toCache).Msg("GetMissionsForToday")
	entityType := enums.MissionEntity
	userID := m.userID
	mEmpty := models.Mission{}

	reviews, err := m.repos.Review.FetchTodayReviews(userID, entityType)
	log.Info().Interface("FetchTodayReviews",reviews)
	if err != nil {
		return mEmpty,fmt.Errorf(enums.UnableToFetchTodayCardReviews + "%w", err)
	}
	getReviewID := func(review models.Review) int64 {
		return review.EntityID
	}
	err = models.AddSkinIfNotExist(toCache,reviews, getReviewID)
	if err != nil {
		return mEmpty,err
	}
	err = m.fetchAndProcessNewMissions(len(reviews), toCache)
	if err != nil {
		return mEmpty,err
	}
	
    infra.SetCache(ctx, toCache, mKey)
	log.Info().Interface("FetchMission",toCache.IDs)
	// really need to be an  array?
	missions, err := m.repos.Mission.FetchMission(ctx,mLimit,toCache.IDs)
	 
	if err != nil || len(missions) == 0 {
		return mEmpty, fmt.Errorf(enums.UnableToFetchSkinsBasedOnReviews + "%w", err)
	}
	mission := missions[0]
	// wrong data it's returning int instead of Rewards
	infra.SetCache(ctx, mission.Rewards, rdKey)
	log.Info().Interface("mission",mission).Msg("GetMissionsForToday-output")
	 
	return mission,nil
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