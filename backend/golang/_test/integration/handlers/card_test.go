package handlers_test

import (
	"fmt"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
)

func TestGetCardsHandler(t *testing.T) {
	// Define test cases
	tests := []struct {
		name           string
		userIDParam    string
		expectedStatus int
		expectedBody   gin.H
	}{
		{
			name:           "Valid User ID",
			userIDParam:    "1",
			expectedStatus: http.StatusAccepted,
			expectedBody:   gin.H{"message": enums.CardsFetchedSuccessfully},
		},
		{
			name:           "Unable to Parse User ID",
			userIDParam:    "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   gin.H{"message": enums.UnableToParse},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a request
			req, _ := http.NewRequest(http.MethodGet, "/cards?userId="+tt.userIDParam, nil)

			// Create a response recorder
			rr := httptest.NewRecorder()
			// Serve the request
			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var response gin.H
			err := json.Unmarshal(rr.Body.Bytes(), &response)
			fmt.Printf("InsertReview-Input: %+v\n", response)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedBody["message"], response["message"])
			if tt.expectedBody["data"] != nil {
				assert.True(t, tt.expectedBody["data"] != nil)
			}
		})
	}
}
