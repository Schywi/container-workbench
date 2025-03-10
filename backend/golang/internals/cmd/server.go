 
package cmd

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	router  *gin.Engine
	timeout time.Duration
}

// NewServer creates a new server instance
func NewServer(timeout time.Duration) *Server {
	return &Server{
		router:  gin.Default(),
		timeout: timeout,
	}
}

// Router returns the Gin router for registering routes
func (s *Server) Router() *gin.Engine {
	return s.router
}

// Start starts the HTTP server with graceful shutdown
func (s *Server) Start(port string) {
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: s.router,
	}

	// Start the server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}