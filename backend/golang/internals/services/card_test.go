package services

import (
	"fmt"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	
)

func TestGetCardsForTodayReviewService(t *testing.T) {
	t.Skip()
	ctx := context.Background()
	var userId int64 = 1

	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	sessionRepo := &infra.SessionRepositoryImpl{}  
	userRepo := &infra.UserRepositoryImpl{}  
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
			Session: sessionRepo,
			User: userRepo,
		}
	cardService := NewCardServiceImpl(repos,userId)
	skins, err := cardService.GetCardsForTodayReviewService(ctx)
	fmt.Print("fetched from cardService", skins)
	
	
	t.Run("it should fetch cards based on today reviews", func(t *testing.T) {
		var expectedType *models.SkinIDs
		assert.IsType(t,expectedType,skins)
		assert.Nil(t, err)
		assert.NotNil(t, skins)
		assert.NotEqual(t,len(skins.IDs),0)
	})
	


}