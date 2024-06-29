package services
/*
import (

	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/dto"

	"log"
	"github.com/google/uuid"
)


// TODO need to connect to postgress to update or insert values to array
func ProcessUserSessionData(session dto.Session) ([]models.Card, error){
	
	// verificar se os cards possuem registro de revisão
	// se nao criar registro e popular no banco
	// se sim adicionar (push0 o next review date)
	// TODO: precisa corrigir o retorno precis ser o card_id e o skin_id
	deck, err := infra.FetchUserDeckCards(len(session.Cards),session.Cards, session.UserID)
	if len(deck) > 0 {
		// see if can be handled with goroutine
		reviews := models.CreateReviewsFromEntity(session.UserID , models.CardEntity, deck)
	 	infra.InsertReviews(reviews)
	}
     
     
	// need to filter session.Cards with the values of deck array
    cards := models.FilterCardsNotInDeck(session.Cards, deck)
	// add the nextDate
	nextDate, _ := NextDateReviewAlgorithm()
	// update reviews 
	infra.UpdateReviewsWithNextDate(session.UserID ,cards , nextDate)
 
	return cards, nil
}*/