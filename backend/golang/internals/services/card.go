package services

import (

	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/dto"

	"fmt"
	"log"
	"github.com/google/uuid"
)



func GetCardsForTodayReviewService(userID uuid.UUID) ([]models.Card, error){
	reviewMax := 4
	err := dto.Validate.Var(userID, "required,uuid4")
	if err != nil {
		log.Print("GetCardsForTodayReviewService-invalid-input", err, userID)
		return nil , fmt.Errorf("GetCardsForTodayReviewService-input %w", err)
	}
	
	reviews, err := infra.FetchTodayCardReviews(userID)
	if err != nil {
		log.Print("getAllCardsService-FetchTodayCardReviews-output", err, userID, reviews)
	}

	// need to change , also change the fectch cards to allow skin and cardID
	entityIDs := make([]uuid.UUID,0, len(reviews))
	for _,review := range reviews{
		entityIDs = append(entityIDs, review.EntityID) 
	}

	// newCardsCount > 0 then fetch additional cards that do not have reviews (new cards)
	newCardsCount := reviewMax - len(reviews)
	if newCardsCount > 0 {
		//res, _ := infra.FetchUserDeckCards(newCardsCount,entityIDs, userID)
		//entityIDs = append(entityIDs, res...)
	}
		
	// TTODO corrigir precisa buscar os cards baseado no cardId e skinID
	cards , err := infra.FetchCardsBasedOnReviews(reviewMax,entityIDs)
	if err != nil {
		log.Print("getAllCardsService-FetchCardsBasedOnReviews-output", err, cards, reviews)
	}

	return cards, nil
}

