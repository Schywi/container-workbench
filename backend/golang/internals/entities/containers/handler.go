package containers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	 

	"time"

	"github.com/gin-gonic/gin"
)

// Handler defines the interface for container-related HTTP handlers
type Handler interface {
	SaveExcalidrawData() gin.HandlerFunc
	PutPresignedURL() gin.HandlerFunc
}

// handler implements the Handler interface
type handler struct {
	service Service
	timeout time.Duration

	vld Validator
}

// NewHandler creates a new container handler
// It's called by NewRoute/NewModule that crates a route
func NewHandler(service Service, timeout time.Duration, vld Validator) *handler {
	return &handler{
		service: service,
		timeout: timeout,
		vld:     vld,
	}
}

const (
	serverTimeout = 10 * time.Minute
)

func (h *handler) createTimeoutContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), serverTimeout)
}

 
// SaveExcalidrawData handles the POST request to save Excalidraw session data
func (h *handler) PutPresignedURL() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := h.createTimeoutContext()
		defer cancel()

		// Parse the JSON request body to extract userId
		var request struct {
			UserID int64 `json:"userId"`
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request format: %v", err)})
			return
		}
		log.Print("requestUserID",request.UserID)
		var userID int64 = 1
		// Call the service to get a presigned URL
		presignedURL, err := h.service.PutPresignedURL(ctx,userID )
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate presigned URL: %v", err)})
			return
		}

		// Return the presigned URL to the client
		c.JSON(http.StatusOK, gin.H{"url": presignedURL})
	}
}

// SaveExcalidrawDataHandler handles the POST request to save Excalidraw session data
func (h *handler) SaveExcalidrawData() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, cancel := h.createTimeoutContext()
		defer cancel()

		var userID int64 = 1 // In production, this would come from authentication
 
		// Get the sceneData from form-data
		sceneDataStr := c.PostForm("sceneData")
		if sceneDataStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing sceneData"})
			return
		}

		// Parse the sceneData JSON
		var sceneDataMap map[string]json.RawMessage
		if err := json.Unmarshal([]byte(sceneDataStr), &sceneDataMap); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid sceneData JSON: %v", err)})
			return
		}

		// Extract elements and state from sceneData
		elementsJSON, elementsOK := sceneDataMap["elements"]
		stateJSON, stateOK := sceneDataMap["state"]

		if !elementsOK || !stateOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing elements or state in sceneData"})
			return
		}

		// Create the ExcalidrawData struct
		excalidrawData := ExcalidrawData{
			Elements: string(elementsJSON),
			State:    string(stateJSON),
		}

		// Validate the struct if needed
		if err := h.vld.Struct(excalidrawData); err != nil {
			log.Printf("Error validating parameters: %v", err)
			c.JSON(http.StatusBadRequest,
				gin.H{"message": fmt.Sprintf("Invalid Excalidraw data: %v", err)})
			return
		}

		// Process the session data using the service layer
		// You might need to update your service method to accept the new struct
		if _, err := h.service.ProcessExcalidrawSessionData(c, userID, &excalidrawData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Header("HX-Trigger", "loadFeedback")
		c.JSON(http.StatusOK, gin.H{"message": "Excalidraw data saved successfully"})
	}
}

 
