package services_views

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/rs/zerolog/log"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/services"
	"go_fullstack/views"

	//"go_fullstack/internals/models"
	"go_fullstack/views/components/carousel"
)


func fakeGetCards() []string{
	return []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}
}


const (
	listKey = "imageList"
	varKey  = "currentImageIndex"
	defaultIndex = 0
)

var (
	currentImageIndex = strconv.Itoa(defaultIndex)
	emptyHandlerStatus = enums.HandlerStatus[templ.Component]{}
)

// CarouselResult represents the result of the initializeCarousel function.
type CarouselResult struct {
	ListLength   int64
	Images       []string
	Component    templ.Component
	Error        error
}

// initializeCarousel initializes the carousel with images fetched from database if they are not already present in Redis.
//
// It saves the images to Redis and returns the first element of the array to htmx.
func initializeCarousel(ctx context.Context, userID int64, repos infra.Repositories) CarouselResult {
	listLength, err := infra.Redis.LLen(ctx, listKey).Result()
	if err != nil {
		log.Error().Err(err).Msg("Could not check list length")
		return CarouselResult{Error: err}
	}

	if listLength == defaultIndex {
		images,err := services.GetCardsForTodayReviewService(ctx,userID ,repos)
		if err != nil {
			return CarouselResult{Error: err}
		}

		for _, image := range images {
			if err := infra.Redis.RPush(ctx, listKey, image).Err(); err != nil {
				log.Error().Err(err).Msg("Could not save image")
				return CarouselResult{Error: err}
			}
		}
		backgroundUrl := fmt.Sprintf(`bg-[url('%s')]`, images[defaultIndex] )
		return CarouselResult{
			ListLength: listLength, 
			Images: images , 
			Component:carousel.CurrentReview(backgroundUrl) }
		
	}
	return CarouselResult{ListLength: listLength }
}

// getCurrentImageIndex gets the current image index from Redis or initializes it if not present.
func getCurrentImageIndex(ctx context.Context) (int64, error) {
	val, err := infra.Redis.Get(ctx, varKey).Result()
	if err != nil {
		defaultIndex := 0
		currentImageIndex := strconv.Itoa(defaultIndex)
		if _, err := infra.Redis.Set(ctx, varKey, currentImageIndex, 0).Result(); err != nil {
			return 0, err
		}
		return int64(defaultIndex), nil
	}

	return strconv.ParseInt(val, 10, 64)
}

// handleLastImage handles the case when the last image is reached.
func handleLastImage(ctx context.Context, url string) (enums.HandlerStatus[templ.Component], error) {
	if err := infra.Redis.Del(ctx, listKey, varKey).Err(); err != nil {
		log.Error().Err(err).Msg("Could not delete keys")
	}

	return enums.HandlerStatus[templ.Component]{
		Message: enums.CardsFetchedSuccessfully,
		Code:    enums.HTTPStatusStopHtmxPolling,
		Data:    carousel.CurrentReview(url), 
	}, nil
}

// Initialize redis with proper data and create main htmx page
func HandleIndexPage(repos infra.Repositories)(templ.Component, error) {
	ctx := context.Background()
	var userID int64 = 1
	initialized := initializeCarousel(ctx, userID, repos)
	
	if initialized.Component == nil {
		return  nil, fmt.Errorf(enums.UnableToInitializeCarouselComponent)
	}
	if initialized.Error != nil {
		return nil, initialized.Error
	}

	_, err := getCurrentImageIndex(ctx)
	if err != nil {
		return nil,err
	}
	return 	views.Index(initialized.Images,initialized.Component),nil
}


// HandleCarouselTransition manages the transition of images in a carousel.
// It interacts with a Redis instance to retrieve and update image indices and lists.
//
// This function performs the following operations:
//
// 1. Initializes context and default indices.
//
// 2. Retrieves and updates image list and current index from Redis.
//
// 3. Handles the first retrieval by storing image URLs in Redis if the list is empty.
//
// 4. Increments the current image index and fetches the next image URL if not the last one.
//
// 5. Cleans up Redis keys if the end of the list is reached and returns the last image.
//
// Returns an enums.HandlerStatus indicating the result of the operation.
//
// It is assumed that the Redis client and logger are properly initialized and configured.
// Errors related to Redis operations or conversions are logged and returned appropriately.
//
// Context:
// - ctx: The context for managing cancellation and deadlines. If the context is cancelled, 
//   this function may return an error or incomplete results.
func HandleCarouselTransition(repos infra.Repositories) (enums.HandlerStatus[templ.Component], error) {
	ctx := context.Background()
	var userID int64 = 1

	initialized := initializeCarousel(ctx, userID, repos)
	
	if initialized.Error != nil {
		return emptyHandlerStatus, initialized.Error
	}
   
	currentIndex , err := getCurrentImageIndex(ctx)
	currentIndex++
	if err != nil {
		return emptyHandlerStatus,err
	}
	
	currentImage, err := infra.Redis.LIndex(ctx, listKey, currentIndex).Result()
    if err != nil {
		return emptyHandlerStatus,err
	}

	backgroundUrl := fmt.Sprintf(`bg-[url('%s')]`, currentImage)
	if err := infra.Redis.Incr(ctx,varKey).Err(); err != nil {
		return emptyHandlerStatus,err }
	
	// add one since array starts from position 0
	currentIndex++
	if initialized.ListLength == currentIndex {
		return handleLastImage(ctx , backgroundUrl)
	}

	return enums.HandlerStatus[templ.Component]{
		Message: enums.CardsFetchedSuccessfully,
		Code:    http.StatusOK,
		Data:    carousel.CurrentReview(backgroundUrl),
	}, nil
}