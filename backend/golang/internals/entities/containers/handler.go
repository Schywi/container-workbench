package containers

import (
	"fmt"
	"time"
	"log"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"go_fullstack/internals/toRefactor/dto"
	 
	
)

 // Handler defines the interface for container-related HTTP handlers
type Handler interface {
	SaveExcalidrawData() gin.HandlerFunc
}


// handler implements the Handler interface
type handler struct {
	service Service
	timeout int
}

// NewHandler creates a new container handler
// It's called by NewRoute/NewModule that crates a route
func NewHandler(service Service, timeout int) *handler {
	return &handler{
		service: service,
		timeout: timeout,
	}
}
func (h *handler) createTimeoutContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Duration(h.timeout))
}

// SaveExcalidrawDataHandler handles the POST request to save Excalidraw session data
func (h *handler) SaveExcalidrawData() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, cancel := h.createTimeoutContext()
		defer cancel()
		
		var req ExcalidrawSessionDataRequest
		var userID int64 = 1 // In production, this would come from authentication
	
		// Validate the input from JSON or form-data
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
			return
		}
 
		if err := dto.Validate.Struct(req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Excalidraw data"})
			return
		}

		// Validate and get the file from form-data
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("File error: %v", err)})
			return
		}
		log.Printf("Received file: %s", file.Filename)
	
		// Process the session data using the service layer
		
		if err := h.service.ProcessExcalidrawSessionData(c, &req, file, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Inform frontend of success
		c.JSON(http.StatusOK, gin.H{"message": "Excalidraw data saved successfully"})
	}
}