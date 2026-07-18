package containers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler interface {
	SaveSessionData() gin.HandlerFunc
	PutPresignedURL() gin.HandlerFunc
}

type handler struct {
	service Service
	timeout time.Duration
	vld     Validator
}

func NewHandler(service Service, timeout time.Duration, vld Validator) *handler {
	return &handler{
		service: service,
		timeout: timeout,
		vld:     vld,
	}
}

func (h *handler) createTimeoutContext() (context.Context, context.CancelFunc) {
	timeout := h.timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	return context.WithTimeout(context.Background(), timeout)
}

func (h *handler) getSessionID(c *gin.Context) (string, error) {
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

func (h *handler) PutPresignedURL() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := h.createTimeoutContext()
		defer cancel()

		sessionID, err := h.getSessionID(c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		presignedURL, err := h.service.PutPresignedURL(ctx, sessionID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to generate presigned URL: %v", err)})
			return
		}

		c.JSON(http.StatusOK, gin.H{"url": presignedURL})
	}
}

func (h *handler) SaveSessionData() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := h.createTimeoutContext()
		defer cancel()

		sessionID, err := h.getSessionID(c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		sessionDataStr := c.PostForm("sessionData")
		if sessionDataStr == "" {
			sessionDataStr = c.PostForm("containerData")
		}
		if sessionDataStr == "" {
			sessionDataStr = c.PostForm("sceneData")
		}
		if sessionDataStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing sessionData"})
			return
		}

		var payloadMap map[string]json.RawMessage
		if err := json.Unmarshal([]byte(sessionDataStr), &payloadMap); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid sessionData JSON: %v", err)})
			return
		}

		elementsJSON, elementsOK := payloadMap["elements"]
		stateJSON, stateOK := payloadMap["state"]
		if !elementsOK || !stateOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing elements or state in sessionData"})
			return
		}

		payload := SessionPayload{
			Elements: string(elementsJSON),
			State:    string(stateJSON),
		}

		if err := h.vld.Struct(payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("invalid session data: %v", err)})
			return
		}

		if _, err := h.service.ProcessSessionData(ctx, sessionID, &payload); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Header("HX-Trigger", "loadContainer")
		c.JSON(http.StatusOK, gin.H{"message": "Session data saved successfully"})
	}
}
