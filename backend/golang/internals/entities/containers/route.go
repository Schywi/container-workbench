package containers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

// Module encapsulates the container domain functionality
type Module struct {
	handler Handler
}

// NewModule creates a new container module
func NewModule(service Service, timeout time.Duration, vld Validator) *Module {
	return &Module{
		handler: NewHandler(service, timeout, vld),
	}
}
 

// RegisterRoutes implements the DomainRouteRegistrar interface
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
    router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"}, // Specify allowed origins
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
	 
		MaxAge: 12 * time.Hour, // Cache CORS preflight requests for 12 hours
	}))
	containerRoutes := router.Group("/container")
	{
		containerRoutes.POST("/save", m.handler.SaveExcalidrawData())
		containerRoutes.POST("/", m.handler.GetExcalidrawSession())
		containerRoutes.POST("/presigned-upload", m.handler.PutPresignedURL())
		
	}
}

// Handler returns the container handler for external use
func (m *Module) Handler() Handler {
	return m.handler
}
