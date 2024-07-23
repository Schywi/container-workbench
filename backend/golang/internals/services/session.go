package services

import (
	"fmt"
	"context"
	"encoding/json"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

const (
	getKey = "review_entities"
)

type EntityData struct {
	EntityIDs      []int64
	SubEntityIDs   []int64
	EntityIDMap    map[int64]struct{}
	SubEntityIDMap map[int64]struct{}
}

func processSessionData(entities []models.ReviewEntitiesID) EntityData {
	entityData := EntityData{
		EntityIDs:      make([]int64, 0, len(entities)),
		SubEntityIDs:   make([]int64, 0, len(entities)),
		EntityIDMap:    make(map[int64]struct{}),
		SubEntityIDMap: make(map[int64]struct{}),
	}

	for _, card := range entities {
		entityData.EntityIDs = append(entityData.EntityIDs, card.EntityID)
		entityData.SubEntityIDs = append(entityData.SubEntityIDs, card.SubEntityID)
		entityData.EntityIDMap[card.EntityID] = struct{}{}
		entityData.SubEntityIDMap[card.SubEntityID] = struct{}{}
	}

	return entityData
}


func cachedEntitiesIds(ctx context.Context) (EntityData ,error) {
	reviews, err := infra.Redis.Get(ctx, getKey).Result()
	if err != nil {
        return EntityData{},err
    }
	entities := EntityData{}
	err = json.Unmarshal([]byte(reviews), &entities)
    if err != nil {
        return EntityData{},err
    }

	return entities,nil
}

// verificar se os cards possuem registro de revisão
// se nao criar registro e popular no banco
// se sim adicionar (push o next review date)
func ProcessUserSessionData(ctx context.Context,session dto.Session, repos infra.Repositories) error{
	cached,err := cachedEntitiesIds(ctx)
	if err != nil {
		return 	fmt.Errorf(enums.UnableToFetchUserCards + "%w", err)
	}
	 
	deck, err := repos.Card.FetchUserDeckCards(len(cached.SubEntityIDs),cached.EntityIDs, session.UserID,cached.SubEntityIDs)
	if err != nil {
		return 	fmt.Errorf(enums.UnableToFetchUserCards + "%w", err)
	}
			
	if len(deck) > 0 {
		reviews := models.CreateReviewsFromEntityIfNotExist(session.UserID , enums.CardEntity, deck,)
		toReview := models.Reviews{Reviews: reviews}
	 
		for _, usercard := range deck {
				if _, exists := cached.EntityIDMap[usercard.EntityID]; !exists {
					cached.EntityIDs = append(cached.EntityIDs, usercard.EntityID)
					cached.EntityIDMap[usercard.EntityID] = struct{}{}
				}
				if _, exists := cached.SubEntityIDMap[usercard.SubEntityID]; !exists {
					cached.SubEntityIDs = append(cached.SubEntityIDs, usercard.SubEntityID)
					cached.SubEntityIDMap[usercard.SubEntityID] = struct{}{}
				}
			}

	 	_, err := repos.Review.InsertReviews(toReview)
		if err != nil {
			return fmt.Errorf(enums.UnableToInsertReviews + "%w", err)
		}
	}

	nextDate, _ := NextDateReviewAlgorithm()
	params := infra.UpdateReviewsInput{
		UserID: session.UserID,
		Cards: cached.EntityIDs,
		NextDate: nextDate,
		Skins: cached.SubEntityIDs,
	}

	_ , err = repos.Review.UpdateReviewsWithNextDate(params)
	if err != nil {
		return fmt.Errorf(enums.UnableToUpdateReviewsWithNextDate + "%w", err)
	}
	return  nil
}