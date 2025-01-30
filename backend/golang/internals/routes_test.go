package internals

import (
	"net/http"

	"net/http/httptest"
	"testing"
	"fmt"

	
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/PuerkitoBio/goquery"

	"go_fullstack/internals/enums"
)


func TestRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Initialize the router
	app := &Config{
		Router: gin.Default(),
	}
	app.Routes()

	//difficulties := []session.Difficulties{}
	
//	{"POST", "/session", http.StatusCreated, enums.ReviewsSavedSuccessfully},
	tests := []struct {
		name           string
		method         string
		route          string
		expectedStatus int
		expectedBody   func(*goquery.Document)
	}{
		{   // WORKS
			name:           "Index Page",
			method:         "GET",
			route:          "/",
			expectedStatus: http.StatusOK,
			expectedBody: func(doc *goquery.Document) {
				element := doc.Find(`[data-testid="carouselTemplate"]`)
				assert.NotNil(t,element)
				if element.Length() == 0 {
					t.Errorf("expected data-testid attribute to be rendered, but it wasn't")
				}
			},
		},
		{
			// depends on "Index Page" test to work
			name:           "Update Carousel",
			method:         "GET",
			route:          "/update-carousel",
			expectedStatus: http.StatusOK,
			expectedBody: func(doc *goquery.Document) {
				element := doc.Find(`[data-testid="currentReviewTemplate"]`)
				assert.NotNil(t,element)
				if element.Length() == 0 {
					t.Errorf("expected data-testid attribute to be rendered, but it wasn't")
				}
			},
		},
		{
			// depends on "Index Page" test to work
			// If it reach the last item
			name:           "Update Carousel",
			method:         "GET",
			route:          "/update-carousel",
			expectedStatus: enums.HTTPStatusStopHtmxPolling,
			expectedBody: func(doc *goquery.Document) {
				element := doc.Find(`[data-testid="currentReviewTemplate"]`)
				assert.NotNil(t,element)
				if element.Length() == 0 {
					t.Errorf("expected data-testid attribute to be rendered, but it wasn't")
				}
			},
		},
		/*{ // WORKS
			name:           "Show Difficulty",
			method:         "GET",
			route:          "/session/difficulty",
			expectedStatus: http.StatusOK,
			expectedBody: func(doc *goquery.Document) {
				assert.NotNil(t, doc.Find(`[data-testid="difficultyTemplate"]`))
			},
		},
		{       // Depends on data from /session cache
			name:           "Show Missions",
			method:         "GET",
			route:          "/mission",
			expectedStatus: http.StatusOK,
			expectedBody: func(doc *goquery.Document) {
				assert.NotNil(t, doc.Find(`[data-testid="missionTemplate"]`))
			},
		},
		{   // Testar
			name:           "Save Session Data",
			method:         "POST",
			route:          "/session?difficulty=hard",
			expectedStatus: http.StatusAccepted,
			expectedBody: func(doc *goquery.Document) {
				//assert.NotNil(t, doc.Find(`[data-testid="carouselRewardTemplate"]`))
			},
		},
	{       // Depends on data from /session cache
			name:           "Show Rewards",
			method:         "GET",
			route:          "/session/reward",
			expectedStatus: http.StatusOK,
			expectedBody: func(doc *goquery.Document) {
				assert.NotNil(t, doc.Find(`[data-testid="carouselRewardTemplate"]`))
			},
		},
		{       // Depends on data from /session cache
			name:           "Show Rewards",
			method:         "GET",
			route:          "/session/reward",
			expectedStatus: enums.HTTPStatusStopHtmxPolling,
			expectedBody: func(doc *goquery.Document) {
				assert.NotNil(t, doc.Find(`[data-testid="carouselRewardTemplate"]`))
			},
		},
*/
	
		
		
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.route, nil)
			w := httptest.NewRecorder()

			// Act
			app.Router.ServeHTTP(w, req)
			assert.Equal(t,tt.expectedStatus,w.Result().StatusCode)
			doc, err := goquery.NewDocumentFromReader(w.Result().Body)
			if err != nil {
				t.Fatalf("failed to read template: %v", err)
			}

            fmt.Print(tt.name+"doc", doc)
			// Assert
			tt.expectedBody(doc)
		})
	}

}
