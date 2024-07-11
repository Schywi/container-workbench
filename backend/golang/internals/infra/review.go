package infra

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/uptrace/bun"
	
	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
)

type ReviewRepository interface {
	UpdateReviewsWithNextDate(params UpdateReviewsInput) (sql.Result, error)
	FetchUserReviewBySkins(params UpdateReviewsInput, limit int)([]models.Review, error)
	InsertReviews(toInsert models.Reviews) (sql.Result, error)
	FetchTodayCardReviews(userID int64, entityType string) ([]models.Review, error)
}

type ReviewRepositoryImpl struct {}




func (r *ReviewRepositoryImpl) UpdateReviewsWithNextDate(params UpdateReviewsInput) (sql.Result, error) {
    fmt.Printf("UpdateReviewsWithNextDate-Input: %+v\n", params)
    if err := dto.Validate.Struct(params); err != nil {
        fmt.Printf("UpdateReviewsWithNextDate-Input: %+v\n", err)
        return nil,err
    }

    result, err := Db.NewUpdate().
        Model((*models.Review)(nil)).
        Set("review_dates = array_append(review_dates, ?)", params.NextDate).
        Where("user_id = ?", params.UserID).
        Where("entity_type = ?", enums.CardEntity).
        Where("entity_id IN (?)", bun.In(params.Cards)).
		Where("sub_entity_id IN (?)", bun.In(params.Skins)).
        Exec(context.Background())

    if err != nil {
        fmt.Printf("UpdateReviewsWithNextDate-output: %+v\n", err)
		return nil,err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        fmt.Printf("UpdateReviewsWithNextDate-RowsAffectedError: %+v\n", err)
        return nil,err
    }

    if rowsAffected == 0 {
        fmt.Printf("UpdateReviewsWithNextDate-NoRowsAffected\n")
		return nil,err
    }

    fmt.Printf("UpdateReviewsWithNextDate-output: %+v rows affected\n", rowsAffected)
    return result,nil
}


func (r *ReviewRepositoryImpl) FetchUserReviewBySkins(params UpdateReviewsInput, limit int)([]models.Review, error){
	review := []models.Review{}
	err := Db.NewSelect().
        Model(&review).
        Where("user_id = ?", params.UserID).
		Where("entity_type = ?", enums.CardEntity).
		Where("entity_id IN (?)", bun.In(params.Cards)).
		Where("sub_entity_id IN (?)", bun.In(params.Skins)).
		Limit(1).Scan(context.Background())

	if err != nil {
		fmt.Printf("InsertReview-Input: %+v\n", err)
		return nil, err
	}
	fmt.Printf("FetchUserReviewBySkins-output: %+v\n",  review)
	return review, nil
}

func (r *ReviewRepositoryImpl) InsertReviews(toInsert models.Reviews) (sql.Result, error) {
	fmt.Printf("InsertReview-Input: %+v\n", toInsert)
	reviews := toInsert.Reviews

	if err := dto.Validate.Struct(toInsert); err != nil {
		fmt.Printf("InsertReview-Input: %+v\n", err)
		return nil , err
	}

    res, err := Db.NewInsert().Model(&reviews).Exec(context.Background())
	fmt.Printf("InsertReview-Debug: %+v\n", res)
    if err != nil {
        return nil, fmt.Errorf("failed to insert review: %w", err)
    }
	fmt.Printf("InsertReview-Debug: %+v\n", res)
    return res, nil
}

// can be more generic , pass models.EntityType
func (r *ReviewRepositoryImpl) FetchTodayCardReviews(userID int64, entityType string) ([]models.Review, error) {
	fmt.Printf("FetchTodayCardReviews-output: %+v\n", userID)
	log.Print("FetchTodayCardReviews-input", userID, entityType)
	review :=  make([]models.Review, 4) 
	today := time.Now().Format("2006-01-02")
	log.Print("FetchTodayCardReviews-debug", review, today)

	err := Db.NewSelect().Model(&review).
		Column("entity_id", "sub_entity_id").
		Where("user_id = ?", userID).
		Where("entity_type = ?", entityType).
		Where("? = ANY(review_dates)", today).
		Scan(context.Background())
	log.Print("FetchTodayCardReviews-debug", review)
	if err != nil {
		log.Print("FetchTodayCardReviews-output", err, today, review)
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	
	fmt.Printf("FetchTodayCardReviews-output: %+v\n", review)
    return review, nil
}