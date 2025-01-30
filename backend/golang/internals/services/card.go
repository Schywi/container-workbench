package services

import (
	"fmt"
	"context"

    "github.com/rs/zerolog/log"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
	"go_fullstack/internals/infra"
)

type CardService interface {
	GetCardsForTodayReviewService(ctx context.Context) (*models.SkinIDs, error)
	GetCarouselItems(ctx context.Context, userID int64, repos infra.Repositories) (*models.SkinIDs, error)
    GetCardQuotes(ctx context.Context, repos infra.Repositories, cardId int64) (models.Quotes,error)
}

type CardServiceImpl struct {
	userID      int64
	repos       infra.Repositories
}

type ServiceParams struct {
	Repos  infra.Repositories
	UserID int64
}

const (
	rKey = enums.ReviewEntity
)
 
func NewCardServiceImpl(repos infra.Repositories, userID int64) *CardServiceImpl {
	return &CardServiceImpl{
		userID: userID,
		repos: repos,
	}
}
func (c *CardServiceImpl) GetCarouselItems(ctx context.Context, userID int64, repos infra.Repositories) (*models.SkinIDs, error) {
	log.Info().Msg("GetCarouselItems")
	skins , err:= c.GetCardsForTodayReviewService(ctx)
	if skins == nil || err != nil {
		return nil , fmt.Errorf(enums.UnableToFetchCards + "<- %w", err)
	}
	 
	if len(skins.Images) <= 1 {
		return nil, fmt.Errorf(enums.UnableToFetchCards)
	}
	return skins,nil
}


func (c *CardServiceImpl) GetCardQuotes(ctx context.Context, repos infra.Repositories, cardID int64) (models.Quotes,error){
	limit:= 1
	return repos.Card.FetchQuotes(limit, cardID)
}


// GetCardsForTodayReviewService retrieves the cards for today's review.
// It fetches today's card reviews, processes session data, fetches new user cards if needed,
// caches the processed data, and fetches skins based on reviews.
// Returns a slice of image links or an error if any step fails.
func (c *CardServiceImpl) GetCardsForTodayReviewService(ctx context.Context) (*models.SkinIDs, error){
	log.Info().Msg("GetCardsForTodayReviewService")
	toCache := models.Initialize()
	log.Info().Interface("InitializedToCache", toCache)
	reviewMax := 4
	entityType := enums.SkinsEntity

	reviews, err := c.repos.Review.FetchTodayReviews(c.userID, entityType)
	log.Info().Interface("reviews", reviews).Msg("FetchTodayReviews-output")
	if err != nil {
		return nil,fmt.Errorf(enums.UnableToFetchTodayCardReviews + "%w", err)
	}

	getReviewID := func(review models.Review) int64 {
		return review.EntityID
	}

	err = models.AddSkinIfNotExist(toCache,reviews, getReviewID)
	if err != nil {
		return nil,err
	}
	log.Info().Interface("toCache", toCache).Msg("AddSkinIfNotExist-reviews")

	c.fetchAndProcessNewCards(ctx,reviewMax,toCache)
	 
    err = infra.SetCache(ctx, toCache, rKey)
	if err != nil {
		return nil, err
	}
	skins, err := c.repos.Card.FetchSkins(reviewMax, toCache.IDs)
	log.Info().Interface("skins", skins).Msg("FetchSkins-output")
	if err != nil || len(skins) == 0 {
		return nil, fmt.Errorf(enums.UnableToFetchSkinsBasedOnReviews + "%w", err)
	}
	toCache.Images = extractSkinImageLinks(skins)
	log.Info().Interface("images", toCache.Images ).Msg("extractSkinImageLinks-output")
    
	return toCache,nil
}

// Need to check if the toCache is populated
func (c *CardServiceImpl) fetchAndProcessNewCards(ctx context.Context, reviewMax int, toCache *models.SkinIDs) error {
	defer ctx.Done()
	count := reviewMax - len(toCache.IDs)
	if count > 0 {
		usercards, err := c.repos.Card.FetchUserDeckCards(count, c.userID, toCache.IDs)
		if  len(usercards) == 0 && len(toCache.IDs) == 0 {
			return fmt.Errorf(enums.UnableToFetchUserCards + "%w", err)
		}
		 
		getUserCardID := func(usercard models.UserCards) int64 {
			log.Info().Interface("usercard", usercard )
    
			return usercard.SkinID
		}
		err = models.AddSkinIfNotExist(toCache,usercards, getUserCardID)
		if err != nil {
			return err
		}
		return err
	}
	return nil
}
func extractSkinImageLinks(skins []models.Skins) []string {
	images := make([]string, 0, len(skins))
	for _, skin := range skins {
		images = append(images, skin.ImageLink)
	}
	return images
}


