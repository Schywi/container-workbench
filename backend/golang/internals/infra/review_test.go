package infra
/*
import (

	"testing"
	"time"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
  

	"github.com/stretchr/testify/assert"
)


func TestInsertReviews(t *testing.T) {
	t.Skip()
	const userID int64 = 1
	const cardID int64 = 1
	const skinID int64 = 1
	yesterday := []string{time.Now().AddDate(0, 0, -1).Format("2006-01-02")}

	t.Run("should insert a valid review", func(t *testing.T) {
		toReview := models.Reviews{}
		eloGroup := 1 
		review := models.InstantiateReviewStruct(
			userID, cardID, enums.CardEntity,
			skinID, eloGroup, enums.EloBronze,
			enums.DivisionIV, yesterday,
		)

		toReview.Reviews = append(toReview.Reviews, review)
		insertedReviews, err := InsertReviews(toReview)

		assert.NoError(t, err)
		assert.NotNil(t, insertedReviews)
		
	})

	t.Run("should not insert a review with an invalid EloGroup or property", func(t *testing.T) {
		wrongEloGroup := 7
		toReview := models.Reviews{}
		newReview := models.InstantiateReviewStruct(
			userID, cardID, enums.CardEntity,
			skinID, wrongEloGroup, enums.EloBronze,
			enums.DivisionIV, yesterday,
		)
		toReview.Reviews = append(toReview.Reviews, newReview)
		res, err := InsertReviews(toReview)
		assert.NotNil(t, err)
		assert.Nil(t, res)
		assert.Error(t, err)
	})
}

func TestUpdateReviewsWithNextDate(t *testing.T) {
	t.Skip()
	params := UpdateReviewsInput{
		UserID: 1,
		Cards:[]int64{1},
		Skins:[]int64{1},
		NextDate: "2024-07-05",
	}

	t.Run("should update all user reviews with the next date based on params provided", func(t *testing.T) {
		const expectedEqual int64 = 1
		const expectedGreater int64 = 0
		
		updated, err := UpdateReviewsWithNextDate(params)
		rowsAffected, err := updated.RowsAffected()
		assert.NoError(t, err)
		assert.Equal(t,expectedEqual,rowsAffected)
		assert.GreaterOrEqual(t,rowsAffected,expectedGreater)

		limit := 1
		res,err := FetchUserReviewBySkins(params, limit)
		reviewDates := res[0].ReviewDates
		lastItem := reviewDates[len(reviewDates)-1]
	
		assert.NoError(t,err)
		assert.Equal(t, 2, len(reviewDates))
		assert.Equal(t,params.NextDate,lastItem)
	})

	t.Run("should return error if a param is invalid", func(t *testing.T) {
		params.NextDate = ""
		res , err := UpdateReviewsWithNextDate(params)
		assert.Nil(t, res)
		assert.Error(t, err)

	})

}


func TestFetchTodayCardReviews(t *testing.T) {
	t.Skip()
	const userID int64 = 1
	const cardID int64 = 1
	const skinID int64 = 2

	entityType := enums.CardEntity
	today := []string{time.Now().Format("2006-01-02")}
	eloGroup := 1 
	toReview := models.Reviews{}
	review := models.InstantiateReviewStruct(
			userID, cardID, enums.CardEntity,
			skinID, eloGroup, enums.EloBronze,
			enums.DivisionIV, today,)

	toReview.Reviews = append(toReview.Reviews, review)
	_, err := InsertReviews(toReview)
	assert.NoError(t, err)

	fetchedReviews, err := FetchTodayCardReviews(userID, entityType)
	assert.NoError(t, err)
	assert.NotNil(t, fetchedReviews)
	assert.True(t, len(fetchedReviews) >= 1)
	}
*/