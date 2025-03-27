package main

import (
	"context"
 
	"time"

	//"github.com/go-playground/validator/v10"
	"go_fullstack/internals/cmd"
	ss "go_fullstack/internals/usecases/session"
)

const (
	serverTimeout = 10 * time.Second
	serverPort    = "8080"

	// External service endpoints
	llamaURL = "http://llama-vision-service:8081/infer"
	ttsURL   = "http://kokoro-tts-service:8082/synthesize"
	fluxURL  = "http://flux-t2i-service:8083/generate"
)

func main() {
	ctx := context.Background()
	route := initializeComponents(ctx)
	initializeServer(route)
}

// initializeComponents initializes application components.
func initializeComponents(ctx context.Context) *ss.Module {
	// Create validator
	//v := validator.New()

	// Create repository with service URLs
	sessionRepo := ss.NewRepository(llamaURL, ttsURL, fluxURL)

	// Create service with repository
	sessionService := ss.NewService(sessionRepo)

	// Create module (handler + routes)
	sessionModule := ss.NewModule(sessionService, serverTimeout)

	return sessionModule
}

// initializeServer initializes and starts the HTTP server.
func initializeServer(sessionHandler *ss.Module) {
	srv := cmd.NewServer(serverTimeout)
	router := srv.Router()
	registry := cmd.NewRegistry()
	registry.Add(sessionHandler)
	registry.RegisterAll(router)
	srv.Start(serverPort)
}