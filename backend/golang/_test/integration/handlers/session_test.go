package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/enums"
	"go_fullstack/internals/dto"
	"go_fullstack/internals/models"
)

func TestCreateSessionHandler(t *testing.T) {
	tests := []struct {
		name           string
		input          dto.Session
		expectedStatus int
		expectedBody   gin.H
	}{
		{
			name: "Valid Session",
			input: dto.Session{
				Cards: []models.ReviewEntitiesID{
					{EntityID: 1, SubEntityID: 2},
				},
				Difficulty: enums.GradeEasy,
				UserID:     1,
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   gin.H{"message": enums.ReviewsSavedSuccessfully},
		},
		{
			name:           "Invalid Session Data",
			input:          dto.Session{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   gin.H{"message": enums.InvalidSessionData},
		},
	}

	// Run test cases
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal the input to JSON
			body, _ := json.Marshal(tt.input)

			// Create a request
			req, _ := http.NewRequest(http.MethodPost, "/sessions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create a response recorder
			rr := httptest.NewRecorder()

			// Serve the request
			router.ServeHTTP(rr, req)

			// Check the status code
			assert.Equal(t, tt.expectedStatus, rr.Code)

			// Check the response body
			var response gin.H
			err := json.Unmarshal(rr.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedBody, response)
		})
	}
}



