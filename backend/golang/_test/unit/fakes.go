package unit

import (
	"database/sql"

	"github.com/stretchr/testify/mock"

	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

type FakeCardRepository struct {
	mock.Mock
}

func (f *FakeCardRepository) FetchUserDeckCards(limit int, entityIDs []int64, userID int64, subEntityIDs []int64) (models.ReviewEntitiesIDs, error) {
	args := f.Called(limit, entityIDs, userID, subEntityIDs)
	return args.Get(0).(models.ReviewEntitiesIDs), args.Error(1)
}

func (f *FakeCardRepository) FetchCardsBasedOnReviews(limit int, entityIDs []int64, subEntityIDs []int64) ([]models.Card, error) {
	args := f.Called(limit, entityIDs, subEntityIDs)
	return args.Get(0).([]models.Card), args.Error(1)
}

type FakeReviewRepository struct {
	mock.Mock
}

func (f *FakeReviewRepository) FetchTodayCardReviews(userID int64, entityType string) ([]models.Review, error) {
	args := f.Called(userID, entityType)
	return args.Get(0).([]models.Review), args.Error(1)
}

func (f *FakeReviewRepository) UpdateReviewsWithNextDate(params infra.UpdateReviewsInput) (sql.Result, error) {
	args := f.Called(params)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (f *FakeReviewRepository) FetchUserReviewBySkins(params infra.UpdateReviewsInput, limit int) ([]models.Review, error) {
	args := f.Called(params, limit)
	return args.Get(0).([]models.Review), args.Error(1)
}

func (f *FakeReviewRepository) InsertReviews(toInsert models.Reviews) (sql.Result, error) {
	args := f.Called(toInsert)
	return args.Get(0).(sql.Result), args.Error(1)
}



// MockSQLResult is a mock implementation of the sql.Result interface
type MockSQLResult struct{}

// LastInsertId returns the last insert ID (mock implementation)
func (m MockSQLResult) LastInsertId() (int64, error) {
    return 0, nil
}

// RowsAffected returns the number of rows affected (mock implementation)
func (m MockSQLResult) RowsAffected() (int64, error) {
    return 1, nil
}
