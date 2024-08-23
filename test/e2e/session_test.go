package e2e

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/playwright-community/playwright-go"

	//"go_fullstack/internals/enums"
)

/*
 1-  Need to test , Instantiation of Review Carousel
 2- Changing the Carousel review
 3 - Check the return for code 286 to stop htmx pooling

 4-  Check if the event to show Difficulty is triggered
 5-   Check if the difficulty component is rendered
 6 - simulate user interaction choosing one of the difficulties

 7- Wait for Session response - check if the route is called correctly
 8 - Upon processing , check for session custom event returned
 9 - Check if Reward route is fetched based on the event returned from session
 10 - Check if the reward component is rendered

 11- Check if Reward carousel load
 12- Check if Reward carousel change the image
 13- Check if Reward route sent status code 286 and show the visual novel if  there is
 a reward with high rarity

 Edge cases:
 14- Check what happens when there is only normal our rare rewards
 15- Check what happens when there is only one reward
*/


const (
	HTTPStatusStopHtmxPolling = 286
)


func TestGenerateReviewCarousel(t *testing.T) {
	t.Skip()
	g := setup(t)
	context, err := g.browser.NewContext()
	if err != nil {
		t.Fatalf("could not create context: %v", err)
	}
	defer context.Close()

	page, err := context.NewPage()
	_, err = page.Goto("http://localhost:8080/")
	if err != nil {
		log.Fatalf("could not go to URL: %v", err)
	}


	 t.Run("should instantiate the index Template", func(t *testing.T) {
		// Check if html loadded
		element, err := page.GetByTestId("indexTemplate").IsVisible()
		fmt.Print("index", " element " , element , " err ", err)
		assert.Nil(t,err)
		assert.True(t,element)
		if err != nil {
			t.Fatalf("expected carousel HTML not found: %v", err)
		}
	})
	 
	 t.Run("should instantiate the Review Carousel", func(t *testing.T) {
		// Verify the carousel is visible
		carouselVisible, err := page.Locator(`[data-testid="carouselTemplate"]`).IsVisible()
		log.Print("carouselVisible", carouselVisible, "err", err)
		assert.Nil(t, err)
		assert.True(t, carouselVisible)
		if err != nil {
			t.Fatalf("expected carousel HTML not found: %v", err)
		}
	})


	t.Run("should cycle through each review in the carousel", func(t *testing.T) {
		for i := 0; i <= 3; i++ {
			// Create the selector for the current index
			selector := fmt.Sprintf(`[data-testid="current_reviews_template:%d"]`, i)

			// Check if the current review element is visible
			currentReviewElementVisible, err := page.Locator(selector).IsVisible()
			log.Printf("currentReviewElement%d: %v, err: %v", i, currentReviewElementVisible, err)
			assert.Nil(t, err)
			assert.True(t, currentReviewElementVisible)
			if err != nil || !currentReviewElementVisible {
				t.Fatalf("expected current_reviews_template%d HTML not found: %v", i, err)
			}

			// Wait for 31 seconds to allow the carousel to update
			time.Sleep(31 * time.Second)

			t.Run("should check for a 286 status code to stop htmx polling", func(t *testing.T) {
				// Setup a listener to intercept network requests
				log.Printf("stopHtmxPolling: %v", "input")
			
			
				page.OnRequest(func(request playwright.Request) {
					if request.URL() != "/update-carousel" { 
						t.Errorf("Wrong url found in carousel request")
					}
					
					t.Logf("hx-get request made to /update-carousel")
					data, err := request.Response()
					assert.Nil(t,err)
					headers := data.Headers()
					sReceived := data.Status()
					hTValue, exists := headers["HX-Trigger"]
					if !exists {
						t.Errorf("expected 'HX-Trigger' header not found in the request")
					}

					sExpected := HTTPStatusStopHtmxPolling 
					log.Printf("stopHtmxPolling: %v, err %v", sReceived, err)
					log.Printf("stopHtmxPollingHeader: %v, err %v", hTValue, err)
					if sReceived == sExpected{
						assert.Equal(t,sExpected,sReceived)
						assert.Equal(t,"endSession", hTValue)
						log.Printf("stopHtmxPolling: %v", data)		
						
					}
					
				})
		
			})
		}
	})

	
	
	t.Run("should simulate user interaction and select click on mission button", func(t *testing.T) {
		err := page.Locator(`[data-testid="missionButtonTemplate"]`).Click()
		assert.Nil(t, err)
		// it populate mission cache 
		page.OnRequest(func(request playwright.Request) {
			if request.URL() == "/mission" {
				t.Logf("Get request made to /mission")
			}
			data, err := request.Response()
			assert.Nil(t, err)
			assert.Equal(t,http.StatusOK,data.Status())
		})
	})

	t.Run("should render the difficulty component", func(t *testing.T) {
		// Verify that the difficulty component is visible
		difficultyComponent, err := page.Locator(`[data-testid="difficultyTemplate"]`).IsVisible()
		assert.Nil(t, err)
		assert.True(t, difficultyComponent, "Difficulty component was not rendered")
	})

	t.Run("should select the 'hard' difficulty and process session custom event", func(t *testing.T) {
		err := page.Click(`#hard`)
		assert.Nil(t, err)
		page.OnRequest(func(request playwright.Request) {
			if request.URL() != "/session?difficulty=hard"  { 
				t.Errorf("Wrong url found in session request")
			}
			
			t.Logf("POST request made to /session?difficulty=hard")
			data, err := request.Response()
			assert.Nil(t,err)
			headers := data.Headers()
			sReceived := data.Status()
			sExpected := http.StatusAccepted
			hTValue, exists := headers["HX-Trigger"]
			if !exists {
				t.Errorf("expected 'HX-Trigger' header not found in the request")
			}
			assert.Equal(t,sExpected,sReceived)
			assert.Equal(t,"showReward", hTValue)
			// Listen for the showReward event 
			page.Once("htmx:afterRequest", func(payload interface{}) {
				log.Printf("currentReviewElement: %v", payload)

				//if payload.Target().Attributes()["hx-trigger"] == "showReward" {
				//	t.Logf("Custom event 'showReward' triggered")
				//}
			}) 
		
			
		})
	})


	t.Run("should load and change reward carousel images", func(t *testing.T) {
		// Wait for the reward component to be rendered
		rewardComponent, err := page.Locator(`[data-testid="carousel_views:rewards_template"]`).IsVisible()
		assert.Nil(t, err)
		assert.True(t, rewardComponent)
	
		// Test the reward carousel images loading and changing
		for i := 0; i < 1; i++ {
			currentRewardElement, err := page.Locator(`[data-testid="carousel_views:rewards_template` + strconv.Itoa(i) + `"]`).IsVisible()
			assert.Nil(t, err)
			assert.True(t, currentRewardElement)
			time.Sleep(31 * time.Second) // Simulate waiting for the next image to load
		
			t.Run("should check if reward route sends status code 286 and show visual novel for high rarity reward", func(t *testing.T) {
				page.OnRequest(func(request playwright.Request) {
					if request.URL() != "/session/reward"  { 
						t.Errorf("Wrong url found in session request")
					}
				
					t.Logf("GET request made to /session/reward")
					data, err := request.Response()
					assert.Nil(t, err)
				
			        sExpected := HTTPStatusStopHtmxPolling
					statusReceived := data.Status()
					if statusReceived == sExpected {
						assert.Equal(t, sExpected, statusReceived)
						component, err := page.Locator(`[data-testid="visualNovelRewardTemplate"]`).IsVisible()
						assert.Nil(t, err)
						assert.True(t, component)
					} 

				})
			})
			
		
		}
	})
	


	// Close Playwright
	err = page.Close()
	if err != nil {
		t.Fatalf("could not close page: %v", err)
	}
	err = context.Close()
	if err != nil {
		t.Fatalf("could not close context: %v", err)
	}
	err = g.browser.Close()
	if err != nil {
		t.Fatalf("could not close browser: %v", err)
	}
}
