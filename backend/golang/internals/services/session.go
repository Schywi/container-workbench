package services

import (
	"log"
	"net/http"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)



func ProcessUserSessionData(session dto.Session, repos infra.Repositories) (enums.HandlerStatus){
	entityIDs := make([]int64,0,  len(session.Cards))
	subEntityIDs := make([]int64,0, len(session.Cards))
	entityIDMap := make(map[int64]struct{})
	subEntityIDMap := make(map[int64]struct{})
	for _, card := range session.Cards{
		entityIDs = append(entityIDs, card.EntityID) 
		subEntityIDs = append(subEntityIDs, card.SubEntityID) 
		entityIDMap[card.EntityID] = struct{}{}
		subEntityIDMap[card.SubEntityID] = struct{}{}
	}

	// verificar se os cards possuem registro de revisão
	// se nao criar registro e popular no banco
	// se sim adicionar (push o next review date)
	deck, err := repos.Card.FetchUserDeckCards(len(session.Cards),entityIDs, session.UserID,subEntityIDs)
	if len(deck.UserCards) > 0 {
		reviews := models.CreateReviewsFromEntityIfNotExist(
			session.UserID , 
			enums.CardEntity, 
			deck.UserCards,
		)
		toReview := models.Reviews{
			Reviews: reviews,
		}
	
		for _, id := range deck.EntityIDs {
				if _, exists := entityIDMap[id]; !exists {
					entityIDs = append(entityIDs, id)
					entityIDMap[id] = struct{}{}
				}
			}
	
		for _, id := range deck.SubEntityIDs {
				if _, exists := subEntityIDMap[id]; !exists {
					subEntityIDs = append(subEntityIDs, id)
					subEntityIDMap[id] = struct{}{}
				}
			}
		
		//entityIDs = append(entityIDs, deck.EntityIDs...) 
		//subEntityIDs = append(entityIDs, deck.SubEntityIDs...) 

	 	_, err := repos.Review.InsertReviews(toReview)
		if err != nil {
			 return enums.HandlerStatus{
					Message: enums.UnableToInsertReviews,
					Code: http.StatusInternalServerError,
				}
		}
	}

	if err != nil {
		log.Print("ProcessUserSessionData-output", err)
		return enums.HandlerStatus{
			Message: enums.UnableToFetchUserCards,
			Code: http.StatusInternalServerError,
		}

	}
     
	
	nextDate, _ := NextDateReviewAlgorithm()
	params := infra.UpdateReviewsInput{
		UserID: session.UserID,
		Cards: entityIDs,
		NextDate: nextDate,
		Skins: subEntityIDs,
	}

	_ , err = repos.Review.UpdateReviewsWithNextDate(params)
	if err != nil {
		log.Print("ProcessUserSessionData-output", err)
		return enums.HandlerStatus{
			Message: enums.UnableToUpdateReviewsWithNextDate,
			Code: http.StatusInternalServerError,
		}
	}
	
	return enums.HandlerStatus{
		Message: enums.ReviewsSavedSuccessfully,
		Code: http.StatusCreated,
	}
}