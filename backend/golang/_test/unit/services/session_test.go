package service_unit_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go_fullstack/_test/unit"
	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
)



func TestProcessUserSessionData(t *testing.T) {
	t.Run("it should save reviews successfully", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		session := dto.Session{
			Cards: []models.ReviewEntitiesID{
				{EntityID: 1, SubEntityID: 10},
				{EntityID: 2, SubEntityID: 20},
			},
			Difficulty: enums.GradeHard,
			UserID:     123,
		}

		deck := models.ReviewEntitiesIDs{
			UserCards:  []models.UserCards{{CardID: 1, SkinID: 10}, {CardID: 2, SkinID: 20}},
			EntityIDs:  []int64{1, 2},
			SubEntityIDs: []int64{10, 20},
		}

		mockSQLResult := unit.MockSQLResult{}

		fakeCardRepo.On("FetchUserDeckCards", 2,  deck.EntityIDs, int64(123), deck.SubEntityIDs).Return(deck, nil)
		fakeReviewRepo.On("InsertReviews", mock.Anything).Return(mockSQLResult, nil)
		fakeReviewRepo.On("UpdateReviewsWithNextDate", mock.Anything).Return(mockSQLResult, nil)

		result := services.ProcessUserSessionData(session, repos)

		assert.Equal(t, enums.ReviewsSavedSuccessfully, result.Message)
		assert.Equal(t, http.StatusCreated, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
	})

	t.Run("it should return error if FetchUserDeckCards fails", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		session := dto.Session{
			Cards: []models.ReviewEntitiesID{
				{EntityID: 1, SubEntityID: 10},
			},
			Difficulty: enums.GradeHard,
			UserID:     123,
		}

		fakeCardRepo.On("FetchUserDeckCards", 1, []int64{1}, int64(123), []int64{10}).Return(models.ReviewEntitiesIDs{}, fmt.Errorf("fetch user cards error:"))

		result := services.ProcessUserSessionData(session, repos)

		assert.Equal(t, enums.UnableToFetchUserCards, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
	})

	t.Run("it should return error if InsertReviews fails", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		session := dto.Session{
			Cards: []models.ReviewEntitiesID{
				{EntityID: 1, SubEntityID: 10},
			},
			Difficulty: enums.GradeHard,
			UserID:     123,
		}

		deck := models.ReviewEntitiesIDs{
			UserCards:  []models.UserCards{{CardID: 1, SkinID: 10}},
			EntityIDs:  []int64{1},
			SubEntityIDs: []int64{10},
		}

		mockSQLResult := unit.MockSQLResult{}

		fakeCardRepo.On("FetchUserDeckCards", 1, []int64{1}, int64(123), []int64{10}).Return(deck, nil)
		fakeReviewRepo.On("InsertReviews", mock.Anything).Return(mockSQLResult, fmt.Errorf("insert reviews error"))

		result := services.ProcessUserSessionData(session, repos)

		assert.Equal(t, enums.UnableToInsertReviews, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
	})

	t.Run("it should return error if UpdateReviewsWithNextDate fails", func(t *testing.T) {
		fakeReviewRepo := new(unit.FakeReviewRepository)
		fakeCardRepo := new(unit.FakeCardRepository)

		repos := infra.Repositories{
			Review: fakeReviewRepo,
			Card:   fakeCardRepo,
		}

		session := dto.Session{
			Cards: []models.ReviewEntitiesID{
				{EntityID: 1, SubEntityID: 10},
			},
			Difficulty: enums.GradeHard,
			UserID:     123,
		}

		deck := models.ReviewEntitiesIDs{
			UserCards:  []models.UserCards{{CardID: 1, SkinID: 10}},
			EntityIDs:  []int64{1},
			SubEntityIDs: []int64{10},
		}

		mockSQLResult := unit.MockSQLResult{}
		fakeCardRepo.On("FetchUserDeckCards", 1, []int64{1}, int64(123), []int64{10}).Return(deck, nil)
		fakeReviewRepo.On("InsertReviews", mock.Anything).Return(mockSQLResult, nil)
		fakeReviewRepo.On("UpdateReviewsWithNextDate", mock.Anything).Return(mockSQLResult,  fmt.Errorf("update reviews with next date error") )

		result := services.ProcessUserSessionData(session, repos)

		assert.Equal(t, enums.UnableToUpdateReviewsWithNextDate, result.Message)
		assert.Equal(t, http.StatusInternalServerError, result.Code)

		fakeReviewRepo.AssertExpectations(t)
		fakeCardRepo.AssertExpectations(t)
	})
}
