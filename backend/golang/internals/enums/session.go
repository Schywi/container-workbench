package enums

type ServiceStatus string

// Define constants for the status messages
const (
	// Success
	ReviewsSavedSuccessfully            = "Reviews saved successfully."
	CardsFetchedSuccessfully            = "Cards fetched successfully."

	
	// Sessions
	UnableToInsertReviews               = "Unable to insert reviews."
	UnableToFetchUserCards              = "Unable to fetch user cards."
	UnableToUpdateReviewsWithNextDate   = "Unable to update reviews with the next review date."
	UnableToUnmarshal                   = "Unable to unmarshal handler data"
	UnableToParse                       = "Unable to parse"

	// Cards
	UnableToFetchTodayCardReviews       = "Unable to fetch today card reviews"
	UnableToFetchCardsBasedOnReviews    = "Unable to fetch cards based on reviews"
	
    InvalidSessionData                  = "Invalid session data"
	InvalidCardData                     = "Invalid card data"
	InvalidParameters               	= "Invalid validation parameters"

)


