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
	"go_fullstack/internals/models"
	"go_fullstack/views"

	//"go_fullstack/internals/models"
	"go_fullstack/views/components/carousel"
)

const (
	listKey = "imageList:"
	varKey  = "currentImageIndex:"
	rewardKey  = "currentImageIndex:reward"
	reviewKey  = "currentImageIndex:review"
	defaultIndex = 0
)

var (
	currentImageIndex = strconv.Itoa(defaultIndex)
	emptyHandlerStatus = enums.HandlerStatus{}
)

// CarouselResult represents the result of the initializeCarousel function.
type CarouselResult struct {
	Images       []string
	Component    templ.Component
	Error        error
}

// CarouselService defines a general interface for carousel-related services
type CarouselService interface {
	GetCarouselItems(ctx context.Context, userID int64, repos infra.Repositories) (*models.SkinIDs, error)
}

// initializeCarousel initializes the carousel with images fetched from database if they are not already present in Redis.
//
// It saves the images to Redis and returns the first element of the array to htmx.
// key is a string associated to an entity can be "reviews" , "rewards" , "missions"
func initializeCarousel(ctx context.Context, userID int64, repos infra.Repositories, carouselService CarouselService, key string) CarouselResult {
	log.Info().Msg("initializeCarousel:listLength not exist")
	skins,err := carouselService.GetCarouselItems(ctx,userID ,repos)
	log.Info().Interface("skins",skins).Msg("initializeCarousel:GetCarouselItems")
	if err != nil {
			log.Info().Err(err).Msg("GetCarouselItems:err")
			return CarouselResult{Error: err}
	}

	for _, image := range skins.Images {
			if err := infra.Redis.RPush(ctx, listKey+key, image).Err(); err != nil {
				log.Error().Err(err).Msg("Could not save image")
				return CarouselResult{Error: err}
			}
	}

	backgroundUrl := fmt.Sprintf(`bg-[url('%s')]`, skins.Images[defaultIndex] )
	log.Info().Interface("skins",skins).Err(err).Msg("initializeCarousel:GetCarouselItems")
		
	return CarouselResult{ 
		Images: skins.Images, 
		Component: carousel.CurrentReview(backgroundUrl),
	}
	
}

func getCarouselLenght(ctx context.Context, key string) (int64, error){
	listLength, err := infra.Redis.LLen(ctx, listKey+key).Result()
	log.Info().Err(err).Int64("listLength",listLength).Msg("initializeCarousel")
	if err != nil {
		log.Error().Err(err).Msg("Could not check list length")
		return 0,err
	}
	return listLength,nil
}


 
// getCurrentImageIndex gets the current image index from Redis or initializes it if not present.
func getCurrentImageIndex(ctx context.Context, key string) (int64, error) {
	val, err := infra.Redis.Get(ctx, varKey+key).Result()
	log.Info().Interface("val", val).Msg("getCurrentImageIndex")
	if err != nil || len(val) == 0 {
		log.Info().Interface("val", val).Msg("getCurrentImageIndex-createCache")
		defaultIndex := 0
		currentImageIndex := strconv.Itoa(defaultIndex)
		if _, err := infra.Redis.Set(ctx, varKey+key, currentImageIndex, 0).Result(); err != nil {
			return 0, err
		}
		return int64(defaultIndex), nil
	}

	return strconv.ParseInt(val, 10, 64)
}

// handleLastImage handles the case when the last image is reached.
func handleLastImage(ctx context.Context, url string, key string) (*enums.HandlerStatus, error) {
	log.Info().Msg("handleLastImage")
	if err := infra.Redis.Del(ctx, listKey+key, varKey).Err(); err != nil {
		log.Error().Err(err).Msg("Could not delete keys")
		return nil,err
	}

	 res := &enums.HandlerStatus{
		Message: enums.CardsFetchedSuccessfully,
		Code:    enums.HTTPStatusStopHtmxPolling,
		Data:    carousel.CurrentReview(url), 
	}
	log.Info().Interface("res",res).Msg("handleLastImage")
	return res , nil
}

// Initialize redis with proper data and create main htmx page
func HandleIndexPage(repos infra.Repositories, service CarouselService , key string)(templ.Component, error) {
	ctx := context.Background()
	var userID int64 = 1
	initialized := initializeCarousel(ctx, userID, repos,service,key)
	
	if initialized.Component == nil {
		return  nil, fmt.Errorf(enums.UnableToInitializeCarouselComponent)
	}
	if initialized.Error != nil {
		return nil, initialized.Error
	}

	_, err := getCurrentImageIndex(ctx,key)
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
func HandleCarouselTransition(repos infra.Repositories, service CarouselService , key string) (*enums.HandlerStatus, error) {
	ctx := context.Background()
 
	length,err := getCarouselLenght(ctx,key)
	if length == 0 {
		return nil, fmt.Errorf("Carousel not instantiated")
	}
   
	currentIndex , err := getCurrentImageIndex(ctx,key)
	if err != nil {
		return nil,err
	}
	
	log.Info().Interface("currentIndex", currentIndex) 
	currentIndex++
	log.Info().Interface("Updated Index", currentIndex) 
	
	fmt.Print("currentIndex ",currentIndex)
	currentImage, err := infra.Redis.LIndex(ctx, listKey+key, currentIndex).Result()
    if err != nil {
		return nil,err
	}

	backgroundUrl := fmt.Sprintf(`bg-[url('%s')]`, currentImage)
	if err := infra.Redis.Incr(ctx,varKey).Err(); err != nil {
		return nil,err 
	}
	
	if (length-1) == currentIndex {
		return handleLastImage(ctx , backgroundUrl,key)
	}

	 res := &enums.HandlerStatus{
		Message: enums.CardsFetchedSuccessfully,
		Code:    http.StatusOK,
		Data:    carousel.CurrentReview(backgroundUrl),
	}
	fmt.Print("HandleCarouselOutput ",res)
	 
	log.Info().Interface("Output", res).Msg("HandleCarouselOutput")
	return res,nil
}