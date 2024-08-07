package infra

import (
	"context"
	"time"
	"fmt"

	"github.com/rs/zerolog/log"

	//"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
)

type SessionRepository interface {
	InsertSession(ctx context.Context, toInsert models.Session) (error)
	GetTodaySession(ctx context.Context, UserID int64) (models.Session, error)
}

type SessionRepositoryImpl struct {}


func (s *SessionRepositoryImpl) GetTodaySession(ctx context.Context, UserID int64) (models.Session, error) {
	log.Info().Msg("GetTodaySession")
	session := make([]models.Session,1)
	today := time.Now().Format("2006-01-02")

	err := Db.NewSelect().
		Model(&session).
		Where("user_id = ?", UserID).
		Where("DATE(creation_date) = ?", today).
		Limit(1).
		Scan(ctx)

	if err != nil {
		log.Error().Err(err).Msg("GetTodaySession-Err")
		return models.Session{}, err
	}
	
	sCurrent := session[0]
	rdFiltered := []*models.SessionRewards{}
	for _, reward := range sCurrent.Rewards {
		if reward.EntityType == enums.SkinsEntity {
			rdFiltered = append(rdFiltered, reward)
		}
	}
	sCurrent.Rewards = rdFiltered
	return sCurrent, nil
}


func (s *SessionRepositoryImpl) InsertSession(ctx context.Context, toInsert models.Session) (error) {
	log.Info().Msg("InsertSession")
	
	/*if err := dto.Validate.Struct(toInsert); err != nil {
		return err
	}*/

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