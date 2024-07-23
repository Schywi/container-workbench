package services_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
	"go_fullstack/internals/infra"
)


func TestProcessUserSessionData(t *testing.T) {
	t.Skip()
	userID := int64(1)
	reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
	cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
	repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
	}

	session := dto.Session{
		Cards: []models.ReviewEntitiesID{
			{EntityID: 1, SubEntityID: 1},
			{EntityID: 2, SubEntityID: 2},
		},
		Difficulty: enums.GradeHard,
		UserID:     userID,
	}

	t.Run("should return cards successfully", func(t *testing.T) {
		status := services.ProcessUserSessionData(session,repos)
		assert.Equal(t, enums.ReviewsSavedSuccessfully, status.Message)
		assert.Equal(t, http.StatusCreated, status.Code)
	})
}