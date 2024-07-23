package services

import (
	"fmt"
	"context"
	"encoding/json"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
)



const (
	setKey = "review_entities"
)
 
func cacheEntitiesIds(ctx context.Context, reviews EntityData) error {
	jsonData, err := json.Marshal(reviews)
    if err != nil {
        return err
    }
	log.Info().Interface("jsonData", jsonData).Msg("cacheEntitiesIds-output")
	return infra.Redis.Set(ctx, setKey, jsonData, 0).Err()
}

func GetCardsForTodayReviewService(ctx context.Context, userID int64, repos infra.Repositories) ([]string, error){
	reviewMax := 4
	entityType := enums.CardEntity

	reviews, err := repos.Review.FetchTodayCardReviews(userID, entityType)
	toCache := processSessionData(reviews)

	if err != nil {
		return nil,fmt.Errorf(enums.UnableToFetchTodayCardReviews + "%w", err)
		
	}
	newCardsCount := reviewMax - len(reviews)
	if newCardsCount > 0 {
		usercards, err := repos.Card.FetchUserDeckCards(newCardsCount, toCache.EntityIDs, userID, toCache.SubEntityIDs)
		log.Info().Interface("usercards", usercards).Err(err).Msg("FetchUserDeckCards-output")
		if err != nil || (len(usercards) == 0 && len(reviews) == 0) {
			return nil, fmt.Errorf(enums.UnableToFetchUserCards + "%w", err)
		}

		if len(usercards) > 0 {
			for _, usercard := range usercards {
				if _, exists := toCache.EntityIDMap[usercard.EntityID]; !exists {
					toCache.EntityIDs = append(toCache.EntityIDs, usercard.EntityID)
					toCache.EntityIDMap[usercard.EntityID] = struct{}{}
				}
				if _, exists := toCache.SubEntityIDMap[usercard.SubEntityID]; !exists {
					toCache.SubEntityIDs = append(toCache.SubEntityIDs, usercard.SubEntityID)
					toCache.SubEntityIDMap[usercard.SubEntityID] = struct{}{}
				}
			}
		}
	}
	cacheEntitiesIds(ctx,toCache)

	skins, err := repos.Card.FetchSkinsBasedOnReviews(reviewMax, toCache.EntityIDs, toCache.SubEntityIDs)
	log.Info().Interface("cards", skins).Err(err).Msg("FetchSkinsBasedOnReviews-output")
	images := make([]string, 0, len(skins))
	for _, skin := range skins {
		images = append(images, skin.ImageLink)
	}

	if err != nil || len(skins) == 0 {
		return nil, fmt.Errorf(enums.UnableToFetchSkinsBasedOnReviews + "%w", err)
	}
	return images,nil
}


