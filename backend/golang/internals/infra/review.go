package infra

import (
	"context"
	"fmt"
	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// Will only work with Postgress
func UpdateReviewsWithNextDate(userID uuid.UUID , cards []uuid.UUID , nextDate string)(error){
	err := Db.NewUpdate().
        Model((*models.Review)(nil)).
        Set("review_dates = array_append(review_dates, ?)", nextDate).
        Where("user_id = ?", userID).
		Where("entity_type = ?", models.CardEntity).
		Where("card_id IN (?)", bun.In(cards)).
		Scan(context.Background())
	log.Print("UpdateReviewsWithNextDate-output", err, cards , nextDate, userID)
	return err
}

func InsertReviews(review []models.Review) ([]models.Review, error) {
	log.Print("InsertReview-input", review)
	if err := dto.Validate.Struct(&review); err != nil {
		log.Print("InsertReview-err-StructReviewNotValid", review)
	}

    res, err := Db.NewInsert().Model(&review).Exec(context.Background())
	log.Print("InsertReview-dbRes", res)
    if err != nil {
        return nil, fmt.Errorf("failed to insert review: %w", err)
    }
	log.Print("InsertReview-output", review)
    return review, nil
}

// can be more generic , pass models.EntityType
func  FetchTodayCardReviews(userID uuid.UUID) ([]models.ReviewEntitiesID, error) {
	reviews := make([]models.ReviewEntitiesID, 0)
	today := time.Now().Format("YYYY-MM-DD")

	// regex only with squilte , with pg use ANY()
	err := Db.NewSelect().Model(&reviews).
		Where("user_id = ?", userID).
		Where("entity_type = ?", models.CardEntity).
		Where("? LIKE ?", bun.Ident("review_dates"), fmt.Sprintf("%%%s%%", today)). 
		Scan(context.Background())
	if err != nil {
		log.Print("FetchTodayCardReviews-output", err, today, reviews)
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	

	log.Print("FetchTodayCardReviews-output", reviews)
    return reviews, nil
}