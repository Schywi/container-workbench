package infra

import (
	"context"
	 
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
)

type SessionRepository interface {
	InsertSession(ctx context.Context, toInsert models.Session) (int64,error)
	InsertSessionRewards(ctx context.Context, toInsert []models.SessionRewards) (error)
	GetTodaySessionRewards(ctx context.Context, UserID int64) ([]models.SessionRewards, error)

}

type SessionRepositoryImpl struct {}



func (s *SessionRepositoryImpl) GetTodaySessionRewards(ctx context.Context, UserID int64) ([]models.SessionRewards, error) {
	log.Info().Msg("GetTodaySession")
	sRewards := make([]models.SessionRewards,1)
	today :=  time.Now().UTC().Format("2006-01-02")
	
	err := Db.NewSelect().
		Model(&sRewards).
		Join("LEFT JOIN sessions AS s").JoinOn("s.id = sr.session_id").
		Where("sr.user_id = s.user_id AND sr.user_id = ?", UserID).
		Where("sr.entity_type = ?", enums.SkinsEntity).
		Where("s.created_at::date = ?", today).
		Scan(ctx)

	if err != nil {
		return nil, err
	}
	if len(sRewards) == 0 {
		return nil,fmt.Errorf(enums.UnableToFetchSessionRewards)
	}
	log.Info().Interface("sRewards",sRewards).Msg("GetTodaySession")
	return sRewards, nil
}


func (s *SessionRepositoryImpl) InsertSession(ctx context.Context, toInsert models.Session) (int64,error) {
	log.Info().Msg("InsertSession")
	
	if err := dto.Validate.Struct(toInsert); err != nil {
		return 0,err
	}
	var lastInsertId int64
    err := Db.NewInsert().Model(&toInsert).Returning("id").Scan(ctx, &lastInsertId)
	log.Info().Interface("lastInsertId",lastInsertId).Msg("InsertSession")
    if err != nil {
        return 0,fmt.Errorf("failed to insert review: %w", err)
    }

	if lastInsertId == 0 { 
		return 0,err
	}
    return lastInsertId,nil
}

 


func (s *SessionRepositoryImpl) InsertSessionRewards(ctx context.Context, toInsert []models.SessionRewards) (error) {
	log.Info().Interface("toInsert", toInsert).Msg("InsertSessionRewards")
	for _,validate := range toInsert {
		if err := dto.Validate.Struct(validate); err != nil {
			log.Error().Err(err).Msg("InsertSessionRewards")
			return err
		}
	}
	
    res, err := Db.NewInsert().Model(&toInsert).Exec(ctx)
    if err != nil {
        return fmt.Errorf("failed to insert review: %w", err)
    }

	rowsAffected,err := res.RowsAffected()
	if err != nil || rowsAffected == 0 { 
		return err
	}
    return nil
}