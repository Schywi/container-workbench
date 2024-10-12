package webapp

import (
	"time"
	 "os"
	"context"
	"testing"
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


  func TestReviewSessionPage(t *testing.T) {
	t.Log("Input")
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel() // Ensure that the context is canceled to release resources
    t.Log("Input")
	g := SetupBrowser()
	value := os.Getenv("URL")// "http://localhost:8080/"
	t.Log("URL", value)
	//value:=  "http://localhost:8080/"
    if value == "" {
	    t.Fatal("Environment variable not set.")
    }
	page,context := g.CreatePage(t, value)
	defer context.Close()

	tc := &TestContext{t: t, page: page}
	tc.testSuite()
	t.Log("Output")
}


func TestReviewSessionPage2(t *testing.T) {
	t.Log("Input")
}
