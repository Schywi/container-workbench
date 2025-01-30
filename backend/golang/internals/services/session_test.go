package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

func TestProcessUserSessionData(t *testing.T) {
	t.Skip()
	ctx := context.Background()

	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	sessionRepo := &infra.SessionRepositoryImpl{}
	userRepo := &infra.UserRepositoryImpl{}
	repos := infra.Repositories{
		Card:    cardRepo,
		Review:  reviewRepo,
		Session: sessionRepo,
		User:    userRepo,
	}
	service := &CardServiceImpl{}

	testSession := dto.Session{
		UserID:     1,
		Difficulty: "hard",
	}
	sessionService := NewSessionServiceImpl(repos, service, testSession.UserID)

	toCache := models.Initialize()

	t.Run("initializeParams", func(t *testing.T) {
		t.Skip()
		params := sessionService.initializeParams(ctx, testSession.UserID)
		fmt.Print(params)
		expected := []cacheParams{}

		assert.NotEqual(t, len(params), 0)
		assert.Greater(t, len(params), 0)
		assert.IsType(t, expected, params)

		for _, p := range params {
			assert.Equal(t, rKey, p.key)
			assert.Nil(t, p.cached)
		}
	})

	t.Run("updateCacheParams", func(t *testing.T) {

		toCache.IDs = []int64{1}
		toCache.New = []int64{2}
		_ = infra.SetCache(ctx, toCache, rKey)
		_ = infra.SetCache(ctx, toCache, mKey)
		params := sessionService.initializeParams(ctx, testSession.UserID)

		t.Run("it should return based on redis cached data", func(t *testing.T) {
			t.Skip()
			err := sessionService.updateCacheParams(ctx, params)
			var expectedType *models.SkinIDs
			assert.Nil(t, err)
			for _, p := range params {
				assert.NotNil(t, p.cached)
				assert.IsType(t, expectedType, p.cached)
			}
		})

		t.Run("It should return an error if the cache is not found and fetching data from Postgres fails.", func(t *testing.T) {
			t.Skip()
			keys := []string{mKey, rKey}
			_ = infra.ClearCache(ctx, keys)

			err := sessionService.updateCacheParams(ctx, params)
			assert.NotNil(t, err)
			for _, p := range params {
				assert.Nil(t, p.cached) // assuming your service fetches data if cache is not found
			}
		})
		// Need to fix the Mission and GetCards TODO
		t.Run("It should fetch from Postgress if the cache is not found", func(t *testing.T) {
			t.Skip()
			keys := []string{mKey, rKey}
			_ = infra.ClearCache(ctx, keys)

			err := sessionService.updateCacheParams(ctx, params)
			assert.NotNil(t, err)
			for _, p := range params {
				assert.Nil(t, p.cached) // assuming your service fetches data if cache is not found
			}
		})
	})

	// Test for error too
	t.Run("insertReviewsIfNeeded", func(t *testing.T) {
		t.Skip()
		params := sessionService.initializeParams(ctx, testSession.UserID)
		var expected int64 = 0
		t.Run("it should insert reviews if needed", func(t *testing.T) {
			t.Skip()
			toCache.New = []int64{2}
			for _, p := range params {
				sessionService.wg.Add(1)
				res := sessionService.insertReviewsIfNeeded(ctx, p.eType, toCache.New)
				fmt.Printf("insertReviewsIfNeeded-TEST: %+v\n", res)
				assert.NotNil(t, res)
				count, _ := res.RowsAffected()
				assert.NotNil(t, count)
				assert.Greater(t, count, expected)
			}
			assert.Equal(t, 0, len(sessionService.errors))
			sessionService.wg.Wait()

		})
		t.Run("it should not insert if the params are incorrect", func(t *testing.T) {
			t.Skip()
			toCache.New = []int64{2}
			eType := "cards"
			sessionService.wg.Add(1)
			res := sessionService.insertReviewsIfNeeded(ctx, eType, toCache.New)
			assert.Nil(t, res)
			assert.Equal(t, 1, len(sessionService.errors))
			sessionService.wg.Wait()
		})
	})

	// Test for error too
	t.Run("updateReviews", func(t *testing.T) {
		t.Skip()
		nextDate := time.Now().Format("2006-01-02")
		params := sessionService.initializeParams(ctx, testSession.UserID)
		var expected int64 = 0
		t.Run("it should update reviews with nextdate", func(t *testing.T) {
			t.Skip()
			toCache.IDs = []int64{1}
			for _, p := range params {
				sessionService.wg.Add(1)
				res := sessionService.updateReviews(ctx, nextDate, p.eType, toCache.IDs)
				assert.Equal(t, 0, len(sessionService.errors))
				assert.NotNil(t, res)
				count, _ := res.RowsAffected()
				assert.Greater(t, count, expected)
			}
			sessionService.wg.Wait()
		})
		t.Run("it should not update reviews if there is no corresponding register in postgress", func(t *testing.T) {
			t.Skip()
			toCache.IDs = []int64{3}
			for _, p := range params {
				sessionService.wg.Add(1)
				res := sessionService.updateReviews(ctx, nextDate, p.eType, toCache.IDs)
				assert.Nil(t, res)
			}
			assert.Equal(t, 2, len(sessionService.errors))
			sessionService.wg.Wait()
		})
	})

	// Test for error too
	t.Run("updateUserEntities", func(t *testing.T) {
		t.Skip()
		var expected int64 = 0
		params := sessionService.initializeParams(ctx, testSession.UserID)
		t.Run("it should update the user entity based on entity type", func(t *testing.T) {
			t.Skip()
			toCache.New = []int64{2}
			for _, p := range params {
				sessionService.wg.Add(1)
				res := sessionService.updateUserEntities(ctx, p.eType, toCache.New, p.updateRepo)
				assert.Equal(t, 0, len(sessionService.errors))
				assert.NotNil(t, res)
				count, _ := res.RowsAffected()
				assert.NotNil(t, count)
				assert.Greater(t, count, expected)
			}
			sessionService.wg.Wait()

		})
		t.Run("it should not update the user entity if there is no corresponding register on postgress", func(t *testing.T) {
			t.Skip()
			toCache.New = []int64{3}
			for _, p := range params {
				sessionService.wg.Add(1)
				res := sessionService.updateUserEntities(ctx, p.eType, toCache.New, p.updateRepo)
				assert.Nil(t, res)
			}
			assert.Equal(t, 2, len(sessionService.errors))
			sessionService.wg.Wait()

		})

	})

	t.Run("processEntityAsync", func(t *testing.T) {
		t.Skip()
		params := sessionService.initializeParams(ctx, testSession.UserID)
		fmt.Printf("processEntityAsync-TEST: %+v\n", params)
		t.Run("it should process each param and create or update resources", func(t *testing.T) {
			t.Skip()
			toCache.IDs = []int64{1}
			toCache.New = []int64{2}
			for i := range params {
				p := &params[i]
				p.cached = toCache
			}
			nextDate := time.Now().Format("2006-01-02")

			err := sessionService.processEntityAsync(ctx, nextDate, params)
			assert.Nil(t, err)
		})
		t.Run("it should return error and not process entities if the params are incorrect", func(t *testing.T) {
			t.Skip()
			toCache.IDs = []int64{3}
			toCache.New = []int64{4}
			for i := range params {
				p := &params[i]
				p.eType = "cards"
				p.cached = toCache
			}
			nextDate := ""
			err := sessionService.processEntityAsync(ctx, nextDate, params)
			assert.NotNil(t, err)
			assert.Greater(t, len(err), 0)
		})
	})

	t.Run("ProcessUserSessionData", func(t *testing.T) {
		t.Skip()
		reward := []models.Reward{
			{
				ID:       1,
				Type:     enums.SkinsEntity,
				Rarity:   enums.EpicRarity,
				Quantity: 10,
				ImageUrl: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
			},
		}

		err := infra.SetCache(ctx, reward, rdKey)
		if err != nil {
			assert.Nil(t, err)
		}

		t.Run("distributeRewardsAndSaveSession",func(t *testing.T) {
			t.Skip()
			t.Run("it should save the distribute the reward and save both the session and sessionReward", func(t *testing.T) {
				err := sessionService.distributeRewardsAndSaveSession(ctx,testSession )
				assert.Nil(t, err)
			})
			 
		})
		t.Run("it should process each param and create or update resources", func(t *testing.T) {
			t.Skip()
			err = sessionService.ProcessUserSessionData(ctx, testSession)
			assert.Nil(t, err)
		})

	})

}
