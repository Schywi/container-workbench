 package containers
 
import (
	"github.com/gin-gonic/gin"
)

// Module encapsulates the container domain functionality
type Module struct {
	handler Handler
}

// NewModule creates a new container module
func NewModule(service Service, timeout int) *Module {
	return &Module{
		handler: NewHandler(service, timeout),
	}
}

// RegisterRoutes implements the DomainRouteRegistrar interface
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	containerRoutes := router.Group("/container")
	{
		containerRoutes.POST("/save-excalidraw", m.handler.SaveExcalidrawData())
	}
}

// Handler returns the container handler for external use
func (m *Module) Handler() Handler {
	return m.handler
}
 
 