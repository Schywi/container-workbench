package session

import (
	 
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler defines the interface for session-related HTTP handlers
type Handler interface {
	Orchestrate() gin.HandlerFunc
}

// handler implements the Handler interface
type handler struct {
	service Service
	timeout time.Duration
}

// NewHandler creates a new session handler
func NewHandler(service Service, timeout time.Duration) *handler {
	return &handler{
		service: service,
		timeout: timeout,
	}
}

// Orchestrate handles the /orchestrate endpoint
func (h *handler) Orchestrate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create context with timeout
		ctx := c.Request.Context()
		 

		// Parse request
		var req OrchestrationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		// Call service method
		response, err := h.service.Orchestrate(ctx, &req)
		if err != nil {
			log.Printf("Orchestration error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Return response
		c.JSON(http.StatusOK, response)
	}
}