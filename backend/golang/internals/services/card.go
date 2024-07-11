package services

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/infra"
	"go_fullstack/internals/enums"
)



func GetCardsForTodayReviewService(userID int64, repos infra.Repositories) enums.HandlerStatus {
	reviewMax := 4
	entityType := enums.CardEntity

	log.Info().Int("reviewMax", reviewMax).Int64("userID", userID).Str("entityType", entityType).Msg("GetCardsForTodayReviewService-input")
	reviews, err := repos.Review.FetchTodayCardReviews(userID, entityType)
	log.Info().Interface("reviews", reviews).Err(err).Msg("FetchTodayCardReviews-output")

	if err != nil {
		log.Error().Err(err).Int64("userID", userID).Interface("reviews", reviews).Msg("FetchTodayCardReviews-err")
		return enums.HandlerStatus{
			Message: enums.UnableToFetchTodayCardReviews,
			Code:    http.StatusInternalServerError,
		}
	}


	entityIDs := make([]int64, 0, len(reviews))
	subEntityIDs := make([]int64, 0, len(reviews))
	entityIDMap := make(map[int64]struct{})
	subEntityIDMap := make(map[int64]struct{})

	if len(reviews) > 0 {
		for _, review := range reviews {
			entityIDs = append(entityIDs, review.EntityID)
			subEntityIDs = append(subEntityIDs, review.SubEntityID)
			entityIDMap[review.EntityID] = struct{}{}
			subEntityIDMap[review.SubEntityID] = struct{}{}
		}
	}

	newCardsCount := reviewMax - len(reviews)
	log.Debug().Interface("entityIDs", entityIDs).Interface("subEntityIDs", subEntityIDs).Int("newCardsCount", newCardsCount).Msg("New cards to fetch")

	if newCardsCount > 0 {
		usercards, err := repos.Card.FetchUserDeckCards(newCardsCount, entityIDs, userID, subEntityIDs)
		log.Info().Interface("usercards", usercards).Err(err).Msg("FetchUserDeckCards-output")

		if len(usercards.UserCards) > 0 {
			for _, id := range usercards.EntityIDs {
				if _, exists := entityIDMap[id]; !exists {
					entityIDs = append(entityIDs, id)
					entityIDMap[id] = struct{}{}
				}
			}
	
			for _, id := range usercards.SubEntityIDs {
				if _, exists := subEntityIDMap[id]; !exists {
					subEntityIDs = append(subEntityIDs, id)
					subEntityIDMap[id] = struct{}{}
				}
			}
		}
		

		if err != nil {
			return enums.HandlerStatus{
				Message: enums.UnableToFetchUserCards,
				Code:    http.StatusInternalServerError,
			}
		}
	}




	cards, err := repos.Card.FetchCardsBasedOnReviews(reviewMax, entityIDs, subEntityIDs)
	log.Info().Interface("cards", cards).Err(err).Msg("FetchCardsBasedOnReviews-output")
	
	if err != nil || len(cards) == 0 {
		log.Error().
			Err(err).
			Interface("cards", cards).
			Interface("reviews", reviews).
			Msg("FetchCardsBasedOnReviews-err")

		return enums.HandlerStatus{
			Message: enums.UnableToFetchCardsBasedOnReviews,
			Code:    http.StatusInternalServerError,
		}
	}

	return enums.HandlerStatus{
		Message: enums.CardsFetchedSuccessfully,
		Code:    http.StatusAccepted,
		Data:    cards,
	}
}


