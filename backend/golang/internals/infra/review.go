package infra

import (
	"log"
	"github.com/google/uuid"
	"fmt"
	"time"
    "go_fullstack/internals/models"
	"github.com/uptrace/bun"
    "context"
)


func  FetchTodayCardReviews(userID uuid.UUID) ([]models.Review, error) {
	reviews := make([]models.Review, 0)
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