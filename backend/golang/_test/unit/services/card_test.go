package service_unit_test

import (
	"net/http"
	"testing"
	"fmt"

	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/services"
	"go_fullstack/internals/models"
	"go_fullstack/_test/unit"
)


// TO Refactor
func TestGetCardsForTodayReviewService(t *testing.T) {
	t.Skip()
	t.Run("it should return cards fetched successfully", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)
		
		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		reviews := []models.Review{
			{EntityID: 1, SubEntityID: 10},
			{EntityID: 2, SubEntityID: 20},
		}
		
		fakeReviewRepo.On("FetchTodayCardReviews", int64(123), enums.CardEntity).Return(reviews, nil)
		
		expectedUsercards := models.ReviewEntitiesIDs{
			UserCards:    []models.UserCards{{CardID: 3 , SkinID: 30},{CardID: 4 , SkinID: 40}},
			EntityIDs:    []int64{3, 4},
			SubEntityIDs: []int64{30, 40},
		}
		fakeCardRepo.On("FetchUserDeckCards", 2, []int64{1, 2}, int64(123), []int64{10, 20}).Return(expectedUsercards, nil)
	
		
		fakeCardRepo.On("FetchCardsBasedOnReviews", 4, []int64{1, 2,3,4}, []int64{10, 20,30,40}).Return([]models.Card{{}, {}}, nil)

		result := services.GetCardsForTodayReviewService(123, repos)

		assert.Equal(t, enums.CardsFetchedSuccessfully, result.Message)
		assert.Equal(t, http.StatusAccepted, result.Code)
		assert.Len(t, result.Data.([]models.Card), 2)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
	
	})

	t.Run("it should return error if FetchTodayCardReviews fails", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}
		
		fakeReviewRepo.On("FetchTodayCardReviews", int64(123), enums.CardEntity).Return([]models.Review{}, fmt.Errorf("fetch error:"))

		result := services.GetCardsForTodayReviewService(123, repos)

		assert.Equal(t, enums.UnableToFetchTodayCardReviews, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
	
	})

	t.Run("it should return error if FetchUserDeckCards fails", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		reviews := []models.Review{
			{EntityID: 1, SubEntityID: 10},
		}

		fakeReviewRepo.On("FetchTodayCardReviews", int64(123), enums.CardEntity).Return(reviews, nil)  
		usercard := fakeCardRepo.On("FetchUserDeckCards", 3, []int64{1}, int64(123), []int64{10}).Return(models.ReviewEntitiesIDs{}, fmt.Errorf("fetch user cards error:"))

		result := services.GetCardsForTodayReviewService(123, repos)

		assert.Equal(t, enums.UnableToFetchUserCards, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
		usercard.Unset()
	
	})

	t.Run("it should return error if FetchCardsBasedOnReviews fails or return an empty slice", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		reviews := []models.Review{
			{EntityID: 1, SubEntityID: 10},
			{EntityID: 2, SubEntityID: 20},
		}
		
		expectedUsercards := models.ReviewEntitiesIDs{
			UserCards:    []models.UserCards{{CardID: 3 , SkinID: 30},{CardID: 4 , SkinID: 40}},
			EntityIDs:    []int64{3, 4},
			SubEntityIDs: []int64{30, 40},
		}
		fakeReviewRepo.On("FetchTodayCardReviews", int64(123), enums.CardEntity).Return(reviews, nil)
		usercard := fakeCardRepo.On("FetchUserDeckCards", 2, []int64{1, 2}, int64(123), []int64{10, 20}).Return(expectedUsercards, nil)
		fakeCardRepo.On("FetchCardsBasedOnReviews", 4, []int64{1, 2,3,4}, []int64{10, 20,30,40}).Return([]models.Card{}, fmt.Errorf("fetch user cards error:"))

		result := services.GetCardsForTodayReviewService(123, repos)

		assert.Equal(t, enums.UnableToFetchCardsBasedOnReviews, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
		usercard.Unset()
		
	})
	
}
