package services

import (

	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"


	"log"
	"github.com/google/uuid"
)



func GetCardsForTodayReviewService(userID uuid.UUID) ([]models.Card, error){
	reviews, err := infra.FetchTodayCardReviews(userID)

	if err != nil {
		log.Print("getAllCardsService-FetchTodayCardReviews-output", err, userID, reviews)
	}
	entityIDs := make([]uuid.UUID,0, len(reviews))
	for _,review := range reviews{
		entityIDs = append(entityIDs, review.EntityID) 
	}
	limit  := 1
	cards , err := infra.FetchCardsBasedOnReviews(limit,entityIDs)
	if err != nil {
		log.Print("getAllCardsService-FetchCardsBasedOnReviews-output", err, cards, reviews, limit)
	}
	return cards, nil
}