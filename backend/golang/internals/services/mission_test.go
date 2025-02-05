package services

import (
	"fmt"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	
)

func TestGetMissionsForToday(t *testing.T) {
	t.Skip()
	ctx := context.Background()
	var userId int64 = 1

	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	sessionRepo := &infra.SessionRepositoryImpl{}  
	userRepo := &infra.UserRepositoryImpl{}  
	missionRepo := &infra.MissionRepositoryImpl{}  
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
			Session: sessionRepo,
			User: userRepo,
			Mission: missionRepo,
		}
	cardService := NewMissionServiceImpl(repos,userId)
	
	
	
	t.Run("it should fetch missions based on today reviews", func(t *testing.T) {
		missions, err := cardService.GetMissionsForToday(ctx)
		var expectedType *models.Mission
		assert.IsType(t,expectedType,missions)
		assert.Nil(t, err)
		assert.NotNil(t, missions)
	})

	t.Run("it should update and add fetched data to toCache variable", func(t *testing.T) {
		t.Skip()
		toCache := models.Initialize()
		toCache.IDs = []int64{1}
		err := cardService.fetchAndProcessNewMissions(0,toCache)
		assert.Nil(t, err)
		fmt.Print("toCache", toCache)
		assert.Equal(t,2,len(toCache.IDs))
	})
	


}