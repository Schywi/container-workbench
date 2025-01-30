package enums

type ServiceStatus string

// Define constants for the status messages
const (
	// Success
	ReviewsSavedSuccessfully            = "Reviews saved successfully."
	CardsFetchedSuccessfully            = "Cards fetched successfully."
	CarouselNotInstantiated             = "Carousel not instantiated"
	// Views
	UnableToInitializeCarouselComponent = "Unable to initialize carousel component"
	UnableToUpdateCarousel              = "Unable to update carousel"

	
	// Sessions
	UnableToFetchSessionRewards         = "Unable to fetch session rewards "
	UnableToFetchMission                = "Unable to fetch mission"
	UnableToInsertReviews               = "Unable to insert reviews:"
	UnableToUpdateEntities              = "Unable to update entities:"
	UnableToFetchUserCards              = "Unable to fetch user cards."
	UnableToUpdateReviewsWithNextDate   = "Unable to update reviews with the next review date."
	UnableToUnmarshal                   = "Unable to unmarshal handler data"
	UnableToParse                       = "Unable to parse"

	// Cards
	UnableToFetchTodayCardReviews       = "Unable to fetch today card reviews"
	UnableToFetchSkinsBasedOnReviews    = "Unable to fetch skins based on reviews"
	UnableToAppendMissionRewards        = "Unable to append mission rewards "
	UnableToFetchCards   			    = "Unable to fetch cards"
	

    InvalidSessionData                  = "Invalid session data"
	InvalidCardData                     = "Invalid card data"
	InvalidParameters               	= "Invalid validation parameters"

)


