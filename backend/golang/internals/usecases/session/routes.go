package session

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

// Module encapsulates the session domain functionality
type Module struct {
	handler Handler
}

// NewModule creates a new session module
func NewModule(service Service, timeout time.Duration) *Module {
	return &Module{
		handler: NewHandler(service, timeout),
	}
}

// RegisterRoutes implements the DomainRouteRegistrar interface
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"},
		AllowMethods:     []string{"POST"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	sessionRoutes := router.Group("/session")
	{
		sessionRoutes.POST("/orchestrate", m.handler.Orchestrate())
	}
}

// Handler returns the session handler for external use
func (m *Module) Handler() Handler {
	return m.handler
}