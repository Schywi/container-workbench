package containers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	 
)

// Usecase defines the interface for session-related business logic.
type Usecase interface {
	 
	ProcessReviews(ctx context.Context, userID int64) error
	 
	 
}

const (
	// External service endpoints
	baseURL   = "http://localhost:"  
	reviewPort = "8077"
	reviewsURL     = baseURL + reviewPort + "/reviews"
	processReviewsURL = reviewsURL + "/process"  
 
	 
)

// sessionUsecase implements the Usecase interface.
type usecase struct {
}

// NewSessionUsecase creates a new session usecase.
func NewUsecase() *usecase {
	return &usecase{}
}

 

// ProcessCardReviews calls the review microservice to process card reviews.
func (u *usecase) ProcessReviews(ctx context.Context, userID int64) error {
	payload := map[string]interface{}{
		"user_id":     userID,
	}
	var response interface{}
	if err := u.postJSON(processReviewsURL, payload, &response); err != nil {
		return fmt.Errorf("ProcessReviews error: %w", err)
	}
	return nil
}
 
 

// postJSON is a helper method for making POST requests to external services.
func (u *usecase) postJSON(url string, payload interface{}, target interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to POST to %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("non-200 response from %s: %d, %s", url, resp.StatusCode, string(b))
	}

	if target != nil {
		if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
			return fmt.Errorf("failed to decode response from %s: %w", url, err)
		}
	}
	return nil
}
 