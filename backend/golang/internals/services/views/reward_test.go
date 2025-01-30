package services_views

import (
	//"fmt"
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
)


func TestGenerateUserRewardCarousel(t *testing.T) {
	t.Skip()
	ctx := context.Background()

	reviewRepo := &infra.ReviewRepositoryImpl{}
	cardRepo := &infra.CardRepositoryImpl{}
	sessionRepo := &infra.SessionRepositoryImpl{}
	sessionService := &services.SessionServiceImpl{}
	cardService := &services.CardServiceImpl{}

	repos := infra.Repositories{
		Card:   cardRepo,
		Review: reviewRepo,
		Session: sessionRepo,
	}
    services := services.ServicesImpl{
		Session: sessionService,
		Card:    cardService,
	}
	 
	rv := InstantiateRewardView(repos ,services , 1 )

	key := "view:rewards"
	images := []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}
	for _, image := range images {
		infra.Redis.RPush(ctx, listKey+key, image).Err()
	}

	
	t.Run("should generate user reward carousel without cached data", func(t *testing.T) {
		// Simulate a normal operation without a 286 status code
		t.Skip()
		expectedTestID := "carouselRewardTemplate"
		keys := []string{listKey+key}
		infra.ClearCache(ctx ,keys )

		status, err := rv.GenerateUserRewardCarousel(ctx)
		assert.NotNil(t,status)
		if status.Data == nil {
			t.Errorf(enums.UnableToUpdateCarousel)
		}
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
		testTemplateRendering(t, ctx, status.Data, expectedTestID)
	})

	// WORK
	t.Run("should generate user reward carousel with cached data", func(t *testing.T) {
		// Simulate a normal operation without a 286 status code
		t.Skip()
		expectedTestID := "carouselRewardTemplate"

		status, err := rv.GenerateUserRewardCarousel(ctx)
		assert.NotNil(t,status)
		if status.Data == nil {
			t.Errorf(enums.UnableToUpdateCarousel)
		}
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
		testTemplateRendering(t, ctx, status.Data, expectedTestID)
	})

	t.Run("should handle end session with 286 status code", func(t *testing.T) {
		t.Skip()
		// works
		expectedIndex := int64(1)
		currentIndex := strconv.Itoa(int(expectedIndex))
		infra.Redis.Set(ctx, varKey+key, currentIndex, 0).Result()
		expectedTestID := "visualNovelReward"
		// Simulate the HandleCarouselTransition function returning a 286 status code
		skins := []models.Skins{
			{CardID: 1, Rarity: enums.LegendaryRarity},
		}
		infra.SetCache(ctx, skins,key)

		// Need to check if return the correct component
		status, err := rv.GenerateUserRewardCarousel(ctx)
		assert.NotNil(t,status)
		if status.Data == nil {
			t.Errorf(enums.UnableToUpdateCarousel)
		}
		assert.NoError(t, err)
		assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
		testTemplateRendering(t, ctx, status.Data, expectedTestID)
	})


	t.Run("handleEndSession",func(t *testing.T) {
		t.Skip()
		t.Run("should handle end session and return status 286 with most rare skin", func(t *testing.T) {
			// Simulate the cache with skins
		
			skins := []models.Skins{
				{CardID: 1, Rarity: enums.LegendaryRarity},
			}
			expectedTestID := "visualNovelReward"
			infra.SetCache(ctx, skins, key)
	
			status, err := rv.handleEndSession(ctx)
			assert.NotNil(t,status)
			assert.NoError(t, err)
			assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
			assert.NotNil(t, status.Data)
			assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
			testTemplateRendering(t, ctx, status.Data, expectedTestID)
		})
	
		
		t.Run("should handle end session and return status 286 without high rarity skins", func(t *testing.T) {
			t.Skip()
			skins := []models.Skins{
				{CardID: 2, Rarity: enums.CommonRarity},
				{CardID: 3, Rarity: enums.RareRarity},
			}
			expectedTestID := "visualNovelReward"
			infra.SetCache(ctx, skins, key)
	
			status, err := rv.handleEndSession(ctx)
			assert.NoError(t, err)
			assert.NotNil(t,status)
			assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
			assert.Nil(t, status.Data)
			assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
			log.Info().Interface("Data", status)
			testTemplateRendering(t, ctx, status.Data, expectedTestID)
		})
	})

	// OK
	t.Run("getMostRareSkin",func(t *testing.T) {
		t.Skip()
		t.Run("should return the most rare skin", func(t *testing.T) {
			t.Skip()
			skins := []models.Skins{
				{CardID: 1, Rarity: enums.CommonRarity},
				{CardID: 2, Rarity: enums.RareRarity},
				{CardID: 3, Rarity: enums.EpicRarity},
				{CardID: 4, Rarity: enums.LegendaryRarity},
				{CardID: 5, Rarity: enums.MythicRarity},
			}
	
			mostRare := rv.getMostRareSkin(skins)
			assert.NotNil(t, mostRare)
			assert.Equal(t, enums.MythicRarity, mostRare.Rarity)
		})
	
		t.Run("should return nil if there are no rare skins", func(t *testing.T) {
			t.Skip()
			skins := []models.Skins{
				{CardID: 1, Rarity: enums.CommonRarity},
				{CardID: 2, Rarity: enums.RareRarity},
			}
	
			mostRare := rv.getMostRareSkin(skins)
			assert.Nil(t, mostRare)
		})
	})
	
}


