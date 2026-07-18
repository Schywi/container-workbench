package containers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Views interface {
	GetSession() gin.HandlerFunc
}

type views struct {
	t       Template
	service Service
}

func NewViews(service Service) *views {
	return &views{
		t:       NewTemplate(),
		service: service,
	}
}

func (v *views) getSessionID(c *gin.Context) (string, error) {
	sessionID, exists := c.Get("sessionID")
	if !exists {
		return "", fmt.Errorf("session ID not found in context")
	}
	session, ok := sessionID.(string)
	if !ok || session == "" {
		return "", fmt.Errorf("invalid session ID in context")
	}
	return session, nil
}

func (v *views) GetSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		sessionID, err := v.getSessionID(c)
		if err != nil {
			log.Print("session ID error: ", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var req struct {
			Duration  string `form:"duration" json:"duration"`
			SessionID string `form:"sessionId" json:"sessionId"`
		}
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid request parameters: %v", err)})
			return
		}

		if req.SessionID != "" {
			sessionID = req.SessionID
		}

		duration := time.Hour
		if req.Duration != "" {
			parsed, err := time.ParseDuration(req.Duration)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid duration: %v", err)})
				return
			}
			duration = parsed
		}

		containerID, err := v.service.GenerateKnativeServiceName()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		iframeURL, err := v.service.AssignPodToSession(ctx, sessionID, duration, containerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		data := &SessionViewData{
			SessionURL: iframeURL,
		}
		c.Header("Content-Type", "text/html")
		if err := v.t.RenderSessionInline(c.Writer, data); err != nil {
			log.Printf("Error executing inline template: %v", err)
			c.String(http.StatusInternalServerError, "Error rendering content")
		}
	}
}
