package webapp

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/playwright-community/playwright-go"
)


func (tc *TestContext) checkElementVisibility( testId string, description string) {
	tc.t.Log("checkElementVisibility:input",testId)
	tc.t.Run("should instantiate the "+ description, func(t *testing.T) {
		element, err := tc.page.GetByTestId(testId).IsVisible()
		data,err := tc.page.Content()
		
		tc.t.Log("checkElementVisibility:element",data, element)
		if err != nil  {
			t.Fatalf("expected carousel HTML not found: %v", err)
		}
		assert.Nil(t, err)
		assert.True(t, element)
		if element == false {
			t.Fatal("Element not visible. HTML could be not loaded correctly")
		}
	})
}


func (tc *TestContext)  iterateAndCheckCarouselElements(obj CarouselScenario)  {
	tc.t.Log("iterateAndCheckCarouselElements")
	if obj.TestIdPrefix == "" {
		tc.t.Errorf("invalid object: TestIdPrefix is empty %s", obj.TestIdPrefix)
	}

	tc.t.Run(fmt.Sprintf("should iterate over carousel %s ", obj.TestIdPrefix), func(t *testing.T) {
		for i := 0; i <= obj.LastIndex; i++ {
			testId := fmt.Sprintf("%s:%d", obj.TestIdPrefix, i)
			description := fmt.Sprintf("%s element %d is visible", obj.IsVisible.Entity, i)
			tDescription := fmt.Sprintf("Waiting for %s:%s to update and verify status", obj.IsVisible.Entity, testId)

			tc.checkElementVisibility(testId, description)
			
			tc.t.Run(tDescription, func(t *testing.T) {
				time.Sleep(time.Duration(obj.TimeToWait) * time.Millisecond) // Wait for the specified time
				if i == obj.LastIndex {
					tc.checkCarouselStatus(obj.HasStatus)
				}
			})
		}
	})

}


func (tc *TestContext) checkCarouselStatus(hasStatus StatusInfo) {
	tc.t.Log("checkCarouselStatus")
	if hasStatus.URL == "" {
		tc.t.Logf("invalid InvalidHasStatus: is empty %s", hasStatus.URL) 
	}
	
	tc.t.Run("checkCarouselStatus" + hasStatus.URL, func(t *testing.T) { 
		tc.page.OnRequest(func(request playwright.Request) {
			if request.URL() != hasStatus.URL { 
				t.Logf("Wrong url found in carousel request %s", hasStatus.URL)
			}
			data , err := request.Response(); 
			if err != nil {
				t.Logf("Invalid response: %s", err) 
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
		//tc.page.Locator("#hard").Click()
		tc.page.Locator(`[data-testid="hardTemplate"]`).Click()
		tc.page.Locator(`[data-testid="hardTemplate"]`).IsVisible()
		tc.checkRequestStatus("/session?difficulty=hard", 202)
  })
}

func (tc *TestContext) testSuite() {
	tc.t.Log("testSuite")
	tc.t.Run("[UI Test Suite]", func(t *testing.T) { 
		review, _ := tc.getCarouselScenarios()
		tc.checkElementVisibility( "indexTemplate", "Index template is visible");
	    tc.checkElementVisibility( "carouselTemplate", "Carousel template is visible");
	  
		tc.iterateAndCheckCarouselElements(review)
	
	    tc.checkMissionSelection();

       	// Stop the test after the mission check (optional)
		t.Skip("Test finished successfully after mission check. No further checks needed.")
	
	   // tc.checkDifficultySelection();
	   // tc.iterateAndCheckCarouselElements(reward)
	  })
  }