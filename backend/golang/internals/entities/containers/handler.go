package containers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"encoding/json"
	"strconv"
	 
	"time"

	"github.com/gin-gonic/gin"
)

// Handler defines the interface for container-related HTTP handlers
type Handler interface {
	SaveExcalidrawData() gin.HandlerFunc
	GetExcalidrawSession() gin.HandlerFunc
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
func (h *handler) createTimeoutContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), h.timeout)
}
/*
// SaveExcalidrawDataHandler handles the POST request to save Excalidraw session data
func (h *handler) SaveExcalidrawData() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, cancel := h.createTimeoutContext()
		defer cancel()

		var req ExcalidrawSessionDataRequest
		var userID int64 = 1 // In production, this would come from authentication

		// Validate the input from JSON or form-data
		if err := c.ShouldBind(&req); err != nil {
			log.Printf("Error binding query parameters: %v", err) 
			
			c.JSON(http.StatusBadRequest,
				gin.H{"error": fmt.Sprintf("Invalid json parameters: %v", err)})
			return
		}

		if err := h.vld.Struct(req); err != nil {
			log.Printf("Error validating  parameters: %v", err) 
			
			c.JSON(http.StatusBadRequest, 
				gin.H{"message": fmt.Sprintf("Invalid Excalidraw datas: %v", err)})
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

		if _, err := h.service.ProcessExcalidrawSessionData(c, userID, &req); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Inform frontend of success
		c.JSON(http.StatusOK, gin.H{"message": "Excalidraw data saved successfully"})
	}
}
*/


// SaveExcalidrawData handles the POST request to save Excalidraw session data
func (h *handler) PutPresignedURL() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := h.createTimeoutContext()
		defer cancel()

		// Parse the JSON request body to extract userId
		var request struct {
			UserID string `json:"userId"`
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request format: %v", err)})
			return
		}

		// Convert userID from string to int64
		userID, err := strconv.ParseInt(request.UserID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid userId format: %v", err)})
			return
		}

		// Call the service to get a presigned URL
		presignedURL, err := h.service.PutPresignedURL(ctx, userID)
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
        
        // Get the file from form-data
        file, err := c.FormFile("file")
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("File error: %v", err)})
            return
        }
        log.Printf("Received file: %s", file.Filename)
        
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


// GetExcalidrawSession handles a GET request to assign a pod to a user and return an iframe URL.
// It expects two query parameters:
// - duration: an integer (seconds) representing the session duration.
func (h *handler) GetExcalidrawSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := h.createTimeoutContext()
		defer cancel()

		// Bind query parameters into a temporary struct.
		var req struct {
			Duration int64 `form:"duration"`
		}

		if err := c.ShouldBind(&req); err != nil {
			log.Printf("Error binding query parameters: %v", err) // Log the actual error
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request parameters: %v", err)})
			return
		}

		// Convert the duration from seconds to time.Duration.
		duration := time.Duration(req.Duration) * time.Second

		// In this example, we use a fixed userID.
		var userID int64 = 1
		containerID, err := h.service.GenerateKnativeServiceName()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Call the service function to assign a pod.
		iframeURL, err := h.service.AssignPodToUser(ctx, userID, duration, containerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Return the iframe URL in the response.
		c.JSON(http.StatusOK, gin.H{"sessionUrl": iframeURL})
	}
}
