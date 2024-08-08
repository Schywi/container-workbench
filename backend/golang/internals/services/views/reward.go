package services_views

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/rs/zerolog/log"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/services"
	"go_fullstack/internals/models"
	"go_fullstack/views/components/session"
)

type RewardViewImpl  struct {
	Repositories infra.Repositories
	Services  services.ServicesImpl 
}

func InstantiateRewardView(repos infra.Repositories, service services.ServicesImpl ) *RewardViewImpl {
	return &RewardViewImpl{
		Repositories: repos,
		Services:  service,
	}
}

const (
	vrdKey = "view:rewards"
	rCommon = enums.CommonRarity
	rRare = enums.RareRarity
  )


// Generate HTMX components to display user rewards.
// Use the HandleCarouselTransition function to manage the carousel transitions.
// When the carousel reaches the last reward, it should return status code 286 to stop HTMX polling.
// If status code 286 is not returned, it should call the CarouselReward component and build the carousel.
// Based on the return of 286, it should display the VisualNovel component if there are any cards with rarity greater than rare (to be implemented later).
//   - The VisualNovelComponent needs to have data about the quote associated with the rewarded card.
func (r *RewardViewImpl) GenerateUserRewardCarousel(ctx context.Context) (enums.HandlerStatus[templ.Component], error) {
	response, err := HandleCarouselTransition(r.Repositories, r.Services.Session, vrdKey)
	if err != nil {
		return enums.HandlerStatus[templ.Component]{}, err
	}

	if response.Code == 286 {
		log.Info().Msg("GenerateUserRewardCarousel-code 286")
		return r.handleEndSession(ctx)
	}

	return enums.HandlerStatus[templ.Component]{
		Message: enums.CardsFetchedSuccessfully,
		Code:    http.StatusOK,
		Data:    session.CarouselReward(response.Data),
	}, nil
}

// HandleEndSession processes the end of the carousel session.
// The cache key is the same as the key used in the GenerateRewards function of the reward service.
func (r *RewardViewImpl) handleEndSession(ctx context.Context) (enums.HandlerStatus[templ.Component], error) {
	skins, err := infra.GetCache[[]models.Skins](ctx, vrdKey)
	if err != nil {
		return enums.HandlerStatus[templ.Component]{}, err
	}
	
	mrSkin:= r.getMostRareSkin(skins)
	if mrSkin == nil {
		return enums.HandlerStatus[templ.Component]{
			Message: enums.CardsFetchedSuccessfully,
			Code:    enums.HTTPStatusStopHtmxPolling,
		}, nil
	}
	log.Info().Interface("Skins", skins).Msg("handleEndSession")
	card, err := r.Services.Card.GetCardQuotes(ctx, r.Repositories, mrSkin.CardID)
	log.Info().Interface("card", card).Msg("handleEndSession")
	if err != nil {
		return enums.HandlerStatus[templ.Component]{}, err
	}

	
	return enums.HandlerStatus[templ.Component]{
		Message: enums.CardsFetchedSuccessfully,
		Code:    enums.HTTPStatusStopHtmxPolling,
		Data:    session.VisualNovelReward(card),
	}, nil
}


// GetMostRareCardID retrieves the ID of the most rare card
// TOUPDATE
func (r *RewardViewImpl) getMostRareSkin(skins []models.Skins) (*models.Skins) {
	rarityRank := map[string]int{
		enums.CommonRarity:    1,
		enums.RareRarity:      2,
		enums.EpicRarity:      3,
		enums.LegendaryRarity: 4,
		enums.MythicRarity:    5,
	}

	var mostRare *models.Skins

	for _, skin := range skins {
		// Skip skins with Common or Rare rarity
		if skin.Rarity == rCommon || skin.Rarity == rRare {
			continue
		}

		if mostRare == nil || rarityRank[skin.Rarity] > rarityRank[mostRare.Rarity] {
			mostRare = &skin
		}
	}

	return mostRare
}


 