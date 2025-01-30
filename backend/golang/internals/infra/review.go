package infra

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/rs/zerolog/log"
	
	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
)

type ReviewRepository interface {
	UpdateReviewsWithNextDate(ctx context.Context,params UpdateReviewsInput) (sql.Result, error)
	FetchUserReviews(params UpdateReviewsInput, limit int)([]models.Review, error)
	InsertReviews(ctx context.Context,toInsert models.Reviews) (sql.Result, error)
	FetchTodayReviews(userID int64, entityType string) ([]models.Review, error)
}

type ReviewRepositoryImpl struct {}




// Need to update it should update both review for skins and mission
func (r *ReviewRepositoryImpl) UpdateReviewsWithNextDate(ctx context.Context,params UpdateReviewsInput) (sql.Result, error) {
    log.Info().Str("entityType", params.EntityType).Interface("params", params).Msg("UpdateReviewsWithNextDate")
	dto.Validate.Var(params.NextDate,"required,datetime=2006-01-02")
	if err := dto.Validate.Struct(params); err != nil {
        return nil,err
    }
	if Db == nil {
		log.Info().Msg("UpdateReviewsWithNextDate-error-dbNotInstantiated")
		return nil,fmt.Errorf("DBNotInstantiated")
	}

	review := []models.Review{}
    result, err := Db.NewUpdate().
        Model(&review).
        Set("review_dates = array_append(review_dates, ?)", params.NextDate).
        Where("user_id = ?", params.UserID).
        Where("entity_type = ?", params.EntityType).
		Where("entity_id IN (?)", bun.In(params.EntityIDs)).
        Exec(ctx)

	if result == nil {
			return nil , fmt.Errorf("Item to update not found")
	}
	
    if err != nil {
		return nil,err
    }

    rowsAffected, err := result.RowsAffected()
	log.Info().Int64("rowsAffected", rowsAffected).Msg("UpdateReviewsWithNextDate-output")
    if err != nil {
        return nil,err
    }

    if rowsAffected == 0 {
		return nil, fmt.Errorf("Item to update not found")
    }

    return result,nil
}


func (r *ReviewRepositoryImpl) FetchUserReviews(params UpdateReviewsInput, limit int)([]models.Review, error){
	review := []models.Review{}
	err := Db.NewSelect().
        Model(&review).
        Where("user_id = ?", params.UserID).
		Where("entity_type = ?", params.EntityType).
		Where("entity_id IN (?)", bun.In(params.EntityIDs)).
		Limit(1).Scan(context.Background())

	if err != nil {
		fmt.Printf("InsertReview-Input: %+v\n", err)
		return nil, err
	}
	fmt.Printf("FetchUserReviewBySkins-output: %+v\n",  review)
	return review, nil
}

func (r *ReviewRepositoryImpl) InsertReviews(ctx context.Context,toInsert models.Reviews) (sql.Result, error) {
	log.Info().Interface("toInsert", toInsert.Reviews).Msg("InsertReviews")
	reviews := toInsert.Reviews
	if reviews == nil || len(toInsert.Reviews) == 0 {
		return  nil,fmt.Errorf("failed to insert review: invalid input")
	} 
	
	if Db == nil {
		log.Info().Msg("InsertReviews-error-dbNotInstantiated")
		return nil,fmt.Errorf("DBNotInstantiated")
	}
	
	if err := dto.Validate.Struct(toInsert); err != nil {
		return nil , err
	}
    res, err := Db.NewInsert().Model(&reviews).Exec(ctx)
	if res == nil {
		return nil, fmt.Errorf("Item not inserted")
	}
	
	if err != nil {
        return nil,err
    }
	
	rowsAffected, err := res.RowsAffected()
    if err != nil {
        return nil,err
    }

    if rowsAffected == 0 {
		return nil,err
    }

    return res, nil
}

// can be more generic , pass models.EntityType
func (r *ReviewRepositoryImpl) FetchTodayReviews(userID int64, entityType string) ([]models.Review, error) {
	log.Info().Msg("FetchTodayReviews")
	reviews :=  make([]models.Review, 4) 
	today := time.Now().Format("2006-01-02")
	 
	err := Db.NewSelect().Model(&reviews).
		Where("user_id = ?", userID).
		Where("entity_type = ?", entityType).
		Where("? = ANY(review_dates)", today).
		Scan(context.Background())

	if err != nil {
		log.Error().Err(err).Msg("FetchTodayReviews-Err")
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	
	log.Info().Interface("reviews", reviews).Msg("FetchTodayReviews-output")
    return reviews, nil
}