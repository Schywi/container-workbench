package e2e

import (
	"testing"
	"log"
	//"fmt"
	//"github.com/stretchr/testify/assert"
	"time"

	"github.com/playwright-community/playwright-go"
)


func TestGenerateReviewCarousel(t *testing.T) {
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
	 // Step 2: Verify the HTML content is loaded
	element, err := page.QuerySelector("#carousel")
	if err != nil || element == nil {
		t.Fatalf("expected carousel HTML not found: %v", err)
	}

	// Step 3: Verify if the currentReview HTML is present
	currentReviewElement, err := page.QuerySelector("#currentReview")
	if err != nil || currentReviewElement == nil {
		t.Fatalf("expected currentReview HTML not found: %v", err)
	}

	// Step 4: Verify the hx-get request is made every 30s
	// Setup a listener to intercept network requests
	page.OnRequest(func(request playwright.Request) {
		if request.URL() == "/update-carousel" {
			t.Logf("hx-get request made to /update-carousel")
		}
	})

	// Wait for 35 seconds to ensure the periodic request is made
	time.Sleep(35 * time.Second)

	// Step 5: Verify if the currentReview HTML is changed after 30s
	initialBackground, err := currentReviewElement.GetAttribute("class")
	if err != nil {
		t.Fatalf("could not get initial background attribute: %v", err)
	}

	time.Sleep(35 * time.Second) // wait another 35 seconds to ensure the content changes

	updatedBackground, err := currentReviewElement.GetAttribute("class")
	if err != nil {
		t.Fatalf("could not get updated background attribute: %v", err)
	}

	if initialBackground == updatedBackground {
		t.Fatalf("expected currentReview HTML to change, but it did not")
	}

	t.Logf("currentReview HTML successfully changed")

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
