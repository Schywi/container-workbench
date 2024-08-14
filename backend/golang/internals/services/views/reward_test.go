package services_views

import (
	//"fmt"
	"net/http"
	"strconv"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/services"
	
)


func TestGenerateUserRewardCarousel(t *testing.T) {
	t.Skip()
	ctx := context.Background()

	reviewRepo := &infra.ReviewRepositoryImpl{}
	cardRepo := &infra.CardRepositoryImpl{}
	sessionService := &services.SessionServiceImpl{}
	cardService := &services.CardServiceImpl{}

	repos := infra.Repositories{
		Card:   cardRepo,
		Review: reviewRepo,
	}

	rv := RewardViewImpl{
		Repositories: repos,
		Services: services.ServicesImpl{
			Session: sessionService,
			Card:    cardService,
		},
	}
	key := "view:rewards"
	images := []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}
	for _, image := range images {
		infra.Redis.RPush(ctx, listKey+key, image).Err()
	}

	
	
	t.Run("should handle end session with 286 status code", func(t *testing.T) {
		t.Skip()
		expectedIndex := int64(1)
		currentIndex := strconv.Itoa(int(expectedIndex))
		infra.Redis.Set(ctx, varKey+key, currentIndex, 0).Result()
		// Simulate the HandleCarouselTransition function returning a 286 status code
		skins := []models.Skins{
			{CardID: 1, Rarity: enums.LegendaryRarity},
		}
		infra.SetCache(ctx, skins,key)

		// Need to check if return the correct component
		status, err := rv.GenerateUserRewardCarousel(ctx)
		assert.NoError(t, err)
		assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
	})

	// WORK
	t.Run("should generate user reward carousel", func(t *testing.T) {
		// Simulate a normal operation without a 286 status code
		t.Skip()
		status, err := rv.GenerateUserRewardCarousel(ctx)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
	})


	t.Run("handleEndSession",func(t *testing.T) {
		t.Skip()
		t.Run("should handle end session and return status 286 with most rare skin", func(t *testing.T) {
			// Simulate the cache with skins
			t.Skip()
			skins := []models.Skins{
				{CardID: 1, Rarity: enums.LegendaryRarity},
			}
			infra.SetCache(ctx, skins, key)
	
			status, err := rv.handleEndSession(ctx)
			assert.NoError(t, err)
			assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
			assert.NotNil(t, status.Data)
			assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
		})
	
		
		t.Run("should handle end session and return status 286 without high rarity skins", func(t *testing.T) {
			t.Skip()
			skins := []models.Skins{
				{CardID: 2, Rarity: enums.CommonRarity},
				{CardID: 3, Rarity: enums.RareRarity},
			}
			infra.SetCache(ctx, skins, key)
	
			status, err := rv.handleEndSession(ctx)
			assert.NoError(t, err)
			assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
			assert.Nil(t, status.Data)
			assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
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
