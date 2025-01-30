package webapp

import (
	"testing"
	
	"github.com/playwright-community/playwright-go"
)

type TestContext struct {
	t    *testing.T
	page playwright.Page
}

// CarouselScenario holds the information for a carousel scenario
type CarouselScenario struct {
	TestIdPrefix string
	LastIndex  int
	IsVisible    EntityVisibility
	TimeToWait   int // Time to wait in milliseconds
	HasStatus    StatusInfo
}

// EntityVisibility represents the entity visibility information
type EntityVisibility struct {
	Entity string
}

// StatusInfo holds information about status and headers for a request
type StatusInfo struct {
	URL    string
	Status int
	Header string
}

// getCarouselScenarios returns a slice of carousel scenarios (review and reward)
func (tc *TestContext) getCarouselScenarios() (CarouselScenario,CarouselScenario) {
	// Define the review carousel scenario
	review := CarouselScenario{
		TestIdPrefix: "current_reviews_template",
		LastIndex: 1 ,
		IsVisible:    EntityVisibility{Entity: "Review carousel"},
		TimeToWait:   31000, // in milliseconds
		HasStatus:    StatusInfo{URL: "/update-carousel", Status: 286, Header: "endSession"},
	}

	// Define the reward carousel scenario
	reward := CarouselScenario{
		TestIdPrefix: "carousel_views:rewards_template",
		LastIndex:  1,
		IsVisible:    EntityVisibility{Entity: "Reward carousel"},
		TimeToWait:   31000, // in milliseconds
		HasStatus:    StatusInfo{URL: "/session/reward", Status: 286, Header: "showVisualNovel"},
	}

	// Return both scenarios in a slice
	return review, reward
}