package session

import (
	"context"
	"fmt"
)

// Service defines the interface for session-related business logic
type Service interface {
	Orchestrate(ctx context.Context, req *OrchestrationRequest) (*OrchestrationResponse, error)
}

// service implements the Service interface
type service struct {
	repo Repository
}

// NewService creates a new service with the given repository
func NewService(repo Repository) *service {
	return &service{repo: repo}
}

// Orchestrate coordinates calls to different ML services
func (s *service) Orchestrate(ctx context.Context, req *OrchestrationRequest) (*OrchestrationResponse, error) {
	// Call LlamaVision service
	llamaData, err := s.repo.CallLlamaVisionService(req.Text)
	if err != nil {
		return nil, fmt.Errorf("llama vision service error: %w", err)
	}
	feedback := llamaData.Result

	// Call TTS service
	ttsData, err := s.repo.CallTTSService(feedback)
	if err != nil {
		return nil, fmt.Errorf("tts service error: %w", err)
	}

	// Call Flux T2I service
	fluxData, err := s.repo.CallFluxT2IService(feedback)
	if err != nil {
		return nil, fmt.Errorf("flux t2i service error: %w", err)
	}

	// Construct final response
	return &OrchestrationResponse{
		Feedback:       feedback,
		Audio:          ttsData.Audio,
		SampleRate:     ttsData.SampleRate,
		GeneratedImage: fluxData.GeneratedImage,
	}, nil
}