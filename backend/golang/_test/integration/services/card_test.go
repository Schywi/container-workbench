package services_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
	"go_fullstack/internals/infra"
)


func TestGetCardsForTodayReviewServiceIntegration(t *testing.T) {
	t.Skip()
	userID := int64(1)
	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
	}


	// Integration test case
	t.Run("should return cards successfully", func(t *testing.T) {
		status := services.GetCardsForTodayReviewService(userID,repos)
		expected := []models.Card{}
		cards, ok := status.Data.([]models.Card)
		assert.Equal(t, enums.CardsFetchedSuccessfully, status.Message)
		assert.True(t,ok)
		assert.True(t,len(cards) > 0)
		assert.IsType(t,expected,status.Data)
		assert.Equal(t, http.StatusAccepted, status.Code)
		assert.NotNil(t, status.Data)
	})
}