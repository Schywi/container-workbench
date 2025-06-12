package containers

import (
	"log"
	"net/http"
	"fmt"
 

	"time"

	"github.com/gin-gonic/gin"
)

// Views defines the interface for HTML view handlers.
type Views interface {
	GetExcalidrawSession() gin.HandlerFunc
}

// containerViews implements the Views interface.
type views struct {
	t       Template
	service Service
}

// NewViews creates a new Views implementation.
func NewViews(service Service) *views {
	return &views{
		t:       NewTemplate(),
		service: service,
	}
}

// Helper to get sessionID from Gin context
func (h *views) getSessionID(c *gin.Context) (string, error) {
	sessionID, exists := c.Get("sessionID")
	if !exists {
		return "", fmt.Errorf("session ID not found in context")
	}
	return sessionID.(string), nil
}

// GetExcalidrawSession returns a Gin handler that renders the iframe HTML.
func (v *views) GetExcalidrawSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		sessionID, err := v.getSessionID(c)
		if err != nil {
			log.Print("Current Session ID ERR", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		log.Print("Current Session ID", sessionID)

		// Bind query/form parameters into a temporary struct.
		var req struct {
			Duration string `form:"duration" json:"duration"`
			UserID   string `form:"userID" json:"userID"`
		}
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request parameters: %v", err)})
			return
		}

		log.Print("reqStruct", req)
		 
		duration := time.Duration(30000) * time.Second

		// Generate a container (pod) ID.
		containerID, err := v.service.GenerateKnativeServiceName()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Assign a pod to the user and get the iframe URL.
		iframeURL, err := v.service.AssignPodToUser(ctx, sessionID, duration, containerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		data := &ContainerData{
			ContainerURL: iframeURL,
		}
		c.Header("Content-Type", "text/html")
		if err := v.t.RenderContainerInline(c.Writer, data); err != nil {
			log.Printf("Error executing inline template: %v", err)
			c.String(http.StatusInternalServerError, "Error rendering content")
		}
	}
}

 