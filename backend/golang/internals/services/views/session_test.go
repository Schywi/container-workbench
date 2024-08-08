package services_views

import (
	//"fmt"
	"net/http"
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	
	"go_fullstack/internals/infra"
	//"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/services"
	
)


func TestHelperFunctions(t *testing.T) {

	t.Run("InitializeCarousel", func(t *testing.T) {
		ctx := context.Background()
		var userID int64 = 1

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		sessionRepo := &infra.SessionRepositoryImpl{}  
		userRepo := &infra.UserRepositoryImpl{}  
		repos := infra.Repositories{
				Card:   cardRepo,
				Review: reviewRepo,
				Session: sessionRepo,
				User: userRepo,
			}
		cardService := services.NewCardServiceImpl(repos,userID)
		sessionService := services.NewSessionServiceImpl(repos,cardService,userID)
		key := "test"


		// will not work because of SessionEntities and SessionRewards 
		// Should be saved on different tables.
		t.Run("should initialize and populate initialize CarouselResult struct if carousel array is not cached based on sessionService", func(t *testing.T) {
			t.Skip()
			key:= enums.RewardEntity
			result := initializeCarousel(ctx, userID, repos, sessionService, key)

			assert.Nil(t, result.Error)
			assert.Equal(t, 0, int(result.ListLength))
			assert.NotNil(t, result.Images)
			assert.NotEmpty(t, result.Images)
			assert.NotNil(t, result.Component)
		})
		t.Run("should initialize and populate initialize CarouselResult struct if carousel array is not cached based on cardService", func(t *testing.T) {
			t.Skip()
			key:= enums.ReviewEntity
			result := initializeCarousel(ctx, userID, repos, cardService, key)

			assert.Nil(t, result.Error)
			assert.Equal(t, 0, int(result.ListLength))
			assert.NotNil(t, result.Images)
			assert.NotEmpty(t, result.Images)
			assert.NotNil(t, result.Component)
		})

		// WORK
		t.Run("should return listLength if carousel is cached", func(t *testing.T) {
			t.Skip()
			keys := []string{listKey+key}
			infra.ClearCache(ctx, keys)
			images := []string{
				"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
				"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
				"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
			}
			
			for _, image := range images {
				infra.Redis.RPush(ctx, listKey+key, image).Err()
			}
			result := initializeCarousel(ctx, userID, repos, cardService, key)

			assert.Nil(t, result.Error)
			assert.Equal(t, 3, int(result.ListLength))
		})

	})
	// WORKS
	t.Run("GetCurrentImageIndex", func(t *testing.T) {
		t.Skip()
		ctx := context.Background()
		key := "test"
		defaultIndex := int64(0)
		keys := []string{varKey+key}
	
		t.Run("should return default index if not present", func(t *testing.T) {
			t.Skip()
			infra.ClearCache(ctx, keys)
			index, err := getCurrentImageIndex(ctx, key)
	
			assert.NoError(t, err)
			assert.Equal(t, defaultIndex, index)
		})
	
		t.Run("should return current index if present", func(t *testing.T) {
			t.Skip()
			expectedIndex := int64(2)
			currentIndex := strconv.Itoa(int(expectedIndex))
			infra.Redis.Set(ctx, varKey+key, currentIndex, 0).Result()

			index, err := getCurrentImageIndex(ctx, key)
	
			assert.NoError(t, err)
			assert.Equal(t, expectedIndex, index)
		})
	})

	// WORK
	t.Run("HandleLastImage", func(t *testing.T) {
        t.Skip()
		ctx := context.Background()
		key := "test"
		url := "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg"

		t.Run("should handle last image", func(t *testing.T) {
			t.Skip()
			status, err := handleLastImage(ctx, url, key)

			assert.NoError(t, err)
			assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
			assert.NotNil(t, status.Data)
			assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
		})
	})
	
}


// Do not work since it need to fetch data from GetCard
func TestHandleIndexPage(t *testing.T) {
	ctx := context.Background()
	var userId int64 = 1
	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	sessionRepo := &infra.SessionRepositoryImpl{}  
	userRepo := &infra.UserRepositoryImpl{}  
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
			Session: sessionRepo,
			User: userRepo,
		}
	cardService := services.NewCardServiceImpl(repos,userId)
  

	t.Run("should initialize and return index page component based on cardService", func(t *testing.T) {
		key:= enums.ReviewEntity
		keys := []string{listKey+key}
		infra.ClearCache(ctx, keys)
		component, err := HandleIndexPage(repos, cardService, key)

		assert.NoError(t, err)
		assert.NotNil(t, component)
	})
	
}

// OK
func TestHandleCarouselTransition(t *testing.T) {
	t.Skip()
	ctx := context.Background()
	var userId int64 = 1

	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	sessionRepo := &infra.SessionRepositoryImpl{}  
	userRepo := &infra.UserRepositoryImpl{}  
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
			Session: sessionRepo,
			User: userRepo,
		}
	cardService := services.NewCardServiceImpl(repos,userId)
	key := "test"
	images := []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}
	for _, image := range images {
		infra.Redis.RPush(ctx, listKey+key, image).Err()
	}

	t.Run("should handle carousel transition", func(t *testing.T) {
		t.Skip()
		status, err := HandleCarouselTransition(repos, cardService, key)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
	})

	t.Run("should handle last image transition", func(t *testing.T) {
		t.Skip()
		expectedIndex := int64(1)
		currentIndex := strconv.Itoa(int(expectedIndex))
		infra.Redis.Set(ctx, varKey+key, currentIndex, 0).Result()
		
		status, err := HandleCarouselTransition(repos, cardService, key)

		assert.NoError(t, err)
		assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
	})
}
