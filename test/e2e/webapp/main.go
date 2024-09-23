package webapp

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/playwright-community/playwright-go"
)


func (tc *TestContext) checkElementVisibility( testId string, description string) {
	tc.t.Run("should instantiate the "+description, func(t *testing.T) {
		element, err := tc.page.GetByTestId(testId).IsVisible()
		
		if err != nil {
			t.Fatalf("expected carousel HTML not found: %v", err)
		}
		assert.Nil(t, err)
		assert.True(t, element)
	})
}


func (tc *TestContext)  iterateAndCheckCarouselElements(obj CarouselScenario)  {
	if obj.TestIdPrefix == "" {
		tc.t.Errorf("invalid object: TestIdPrefix is empty %s", obj.TestIdPrefix)
	}

	tc.t.Run(fmt.Sprintf("[UI Test] %s Verification", obj.TestIdPrefix), func(t *testing.T) {
		for i := 0; i < obj.NumElements; i++ {
			testId := fmt.Sprintf("%s:%d", obj.TestIdPrefix, i)
			description := fmt.Sprintf("%s element %d is visible", obj.IsVisible.Entity, i)
			tDescription := fmt.Sprintf("Waiting for %s:%s to update and verify status", obj.IsVisible.Entity, testId)

			tc.checkElementVisibility( testId, description)
			
			tc.t.Run(tDescription, func(t *testing.T) {
				time.Sleep(time.Duration(obj.TimeToWait) * time.Millisecond) // Wait for the specified time
				tc.checkCarouselStatus(obj.HasStatus)
			})
		}
	})

}


func (tc *TestContext) checkCarouselStatus(hasStatus StatusInfo) {
	if hasStatus.URL == "" {
		tc.t.Errorf("invalid InvalidHasStatus: is empty %s", hasStatus.URL) 
	}
	
	tc.t.Run("checkCarouselStatus" + hasStatus.URL, func(t *testing.T) { 
		tc.page.OnRequest(func(request playwright.Request) {
			if request.URL() != hasStatus.URL { 
				t.Errorf("Wrong url found in carousel request %s", hasStatus.URL)
			}
			data , err := request.Response(); 
			if err != nil {
				t.Errorf("Invalid response: %s", err) 
			}
			headers := data.Headers()
			hTValue, exists := headers["HX-Trigger"]
		  
			assert.True(t,exists)
			assert.Equal(t,data.Status(),hasStatus.Status)
			assert.Equal(t,hTValue,hasStatus.Header)
		})
	})
   
}



func (tc *TestContext) checkRequestStatus(url string, status int) {
  tc.t.Log("checkRequest")
  tc.page.OnRequest(func(request playwright.Request) {
	if request.URL() != url { 
		tc.t.Errorf("Wrong url found in request %s", url)
	}
	data , err := request.Response(); 
	if err != nil {
		tc.t.Errorf("Invalid response: %s", err) 
	}
	assert.Equal(tc.t,data.Status(),status)
})
  
}

func (tc *TestContext) checkMissionSelection() {
	tc.t.Log("simulateUserInteraction")

	tc.t.Run("should click on mission button and check for mission request", func(t *testing.T) { 
	  tc.page.Locator(`[data-testid="missionButtonTemplate"]`).Click()
	  tc.checkRequestStatus("/mission", 200)
	})
  }

func (tc *TestContext) checkDifficultySelection() {
	tc.t.Log("checkDifficultySelection")

	tc.t.Run("should click on mission button and check for difficulty request", func(t *testing.T) { 
		tc.checkElementVisibility("difficultyTemplate", "Difficulty component is visible");
		tc.page.Locator("#hard").Click()
		tc.checkRequestStatus("/session?difficulty=hard", 202)
  })
}

func (tc *TestContext) testSuite() {
	tc.t.Log("testSuite")
	tc.t.Run("[UI Test Suite]", func(t *testing.T) { 
		review, reward := tc.getCarouselScenarios()
		tc.checkElementVisibility( "indexTemplate", "Index template is visible");

	    tc.checkElementVisibility( "carouselTemplate", "Carousel template is visible");
	    tc.iterateAndCheckCarouselElements(review)
	
	    tc.checkMissionSelection();

	    tc.checkDifficultySelection();
	    tc.iterateAndCheckCarouselElements(reward)
	  })
  }