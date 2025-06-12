package containers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"net/http"

	 
)

// Usecase defines the interface for session-related business logic.
type Usecase interface {
	 
	ProcessReviews(ctx context.Context, userID string) error
	 
	 
}

 

type usecase struct {
	url string
}

 
// NewUsecase creates a new usecase with the given repository and service URLs.
func NewUsecase() *usecase {
	url := os.Getenv("REVIEWS_SERVICE_URL")
	if url == ""{
		url = "http://localhost:8077"
	}
	return &usecase{url: url}
}


 

// ProcessCardReviews calls the review microservice to process card reviews.
func (u *usecase) ProcessReviews(ctx context.Context, userID string) error {
	payload := map[string]interface{}{
		"user_id":     userID,
	}
	
	reviewURL := u.url + "/reviews/process"  
 
	var response interface{}
	if err := u.postJSON(reviewURL, payload, &response); err != nil {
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
 