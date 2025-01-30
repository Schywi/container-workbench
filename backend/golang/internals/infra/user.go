package infra

import (
	"fmt"
    "context"
	"database/sql"

	"github.com/uptrace/bun"
	"github.com/rs/zerolog/log"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
)

type UserRepository interface {
	FetchUserMissions(limit int, userID int64) ([]models.UserMission, error) 
    FetchUserDeckCards(limit int, userID int64, skinIDs []int64) ([]models.UserCards, error)
	UpdateUserMissions(ctx context.Context,params UpdateReviewsInput) (sql.Result, error)  
	UpdateUserCards(ctx context.Context,params UpdateReviewsInput) (sql.Result, error)
}
type UserRepositoryImpl struct {}

func (u *UserRepositoryImpl) UpdateUserMissions(ctx context.Context,params UpdateReviewsInput) (sql.Result, error) {
	log.Info().Str("entityType", params.EntityType).Interface("params", params).Msg("UpdateUserMissions")
	if err := dto.Validate.Struct(params); err != nil {
        return nil,err
    }

	if Db == nil {
		log.Info().Msg("UpdateReviewsWithNextDate-error-dbNotInstantiated")
		return nil,fmt.Errorf("DBNotInstantiated")
	}

    result, err := Db.NewUpdate().
        Model((*models.UserMission)(nil)).
        Set("has_review = ?", enums.HasReviews).
        Where("user_id = ?", params.UserID).
		Where("mission_id IN (?)", bun.In(params.EntityIDs)).
        Exec(ctx)

	fmt.Print("Item to update not found", result)
	if result == nil {
		return nil , fmt.Errorf("Item to update not found")
	}
    if err != nil {
		return nil,err 
    }

	fmt.Print("AffectedCount",result )
    rowsAffected, err := result.RowsAffected()
    if err != nil || rowsAffected == 0 {
        return nil,err
    }
	log.Info().Str("entityType", params.EntityType).Interface("result", result).Msg("UpdateUserMissions-output")
    return result,nil
}


func (u *UserRepositoryImpl) UpdateUserCards(ctx context.Context,params UpdateReviewsInput) (sql.Result, error) {
    log.Info().Str("entityType", params.EntityType).Interface("params", params).Msg("UpdateUserCards")
	if err := dto.Validate.Struct(params); err != nil {
        return nil,err
    }

	if Db == nil {
		log.Info().Msg("UpdateReviewsWithNextDate-error-dbNotInstantiated")
		return nil,fmt.Errorf("DBNotInstantiated")
	}

    result, err := Db.NewUpdate().
        Model((*models.UserCards)(nil)).
        Set("has_review = ?", enums.HasReviews).
        Where("user_id = ?", params.UserID).
		Where("skin_id IN (?)", bun.In(params.EntityIDs)).
        Exec(ctx)

	if result == nil {
		return nil , fmt.Errorf("Item to update not found")
	}	
    if err != nil {
		return nil,err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil || rowsAffected == 0 {
        return nil,err
    }

	log.Info().Str("entityType", params.EntityType).Interface("result", result).Msg("UpdateUserCards-output")
    return result,nil
}

func (u *UserRepositoryImpl) FetchUserMissions(limit int, userID int64) ([]models.UserMission, error) {
	log.Info().Msg("FetchUserMissions")
	missions := make([]models.UserMission, limit)
	if Db == nil {
		return nil, fmt.Errorf("database connection is not initialized")
	}

	err := Db.NewSelect().
		Model(&missions).
		Column("mission_id").
		Where("user_id = ?", userID).
		Where("has_review = ?", enums.NoReviews).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		return nil, fmt.Errorf("failed to fetch UserDeck: %w", err)
	}

	return missions, nil
}

func (u *UserRepositoryImpl) FetchUserDeckCards(limit int, userID int64, skinIDs []int64) ([]models.UserCards, error) {
	log.Info().Msg("FetchUserDeckCards")
	deck := make([]models.UserCards, limit)
	if Db == nil {
		return nil, fmt.Errorf("database connection is not initialized")
	}

	err := Db.NewSelect().
		Model(&deck).
		Column("skin_id").
		Where("user_id = ?", userID).
		Where("has_review = ?", enums.NoReviews).
		Where("skin_id IN (?)", bun.In(skinIDs)).
		Limit(limit).
		Scan(context.Background())

	if err != nil {
		return nil, fmt.Errorf("failed to fetch UserDeck: %w", err)
	}

	return deck, nil
}
