package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Repository defines the interface for external service interactions
type Repository interface {
	CallLlamaVisionService(text string) (*LlamaResponse, error)
	CallTTSService(text string) (*TTSResponse, error)
	CallFluxT2IService(prompt string) (*FluxResponse, error)
}

// repository implements the Repository interface
type repository struct {
	llamaURL string
	ttsURL   string
	fluxURL  string
}

// NewRepository creates a new repository with service URLs
func NewRepository(llamaURL, ttsURL, fluxURL string) *repository {
	return &repository{
		llamaURL: llamaURL,
		ttsURL:   ttsURL,
		fluxURL:  fluxURL,
	}
}

// postJSON is a helper method for making POST requests to services
func (r *repository) postJSON(url string, payload interface{}, target interface{}) error {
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

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode response from %s: %w", url, err)
	}
	return nil
}

// CallLlamaVisionService calls the Llama Vision service
func (r *repository) CallLlamaVisionService(text string) (*LlamaResponse, error) {
	payload := map[string]string{"text": text}
	var llamaData LlamaResponse
	err := r.postJSON(r.llamaURL, payload, &llamaData)
	return &llamaData, err
}

// CallTTSService calls the Text-to-Speech service
func (r *repository) CallTTSService(text string) (*TTSResponse, error) {
	payload := map[string]string{"text": text}
	var ttsData TTSResponse
	err := r.postJSON(r.ttsURL, payload, &ttsData)
	return &ttsData, err
}

// CallFluxT2IService calls the Flux Text-to-Image service
func (r *repository) CallFluxT2IService(prompt string) (*FluxResponse, error) {
	payload := map[string]string{"prompt": prompt}
	var fluxData FluxResponse
	err := r.postJSON(r.fluxURL, payload, &fluxData)
	return &fluxData, err
}