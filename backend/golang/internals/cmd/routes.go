 
package cmd

import (
	"github.com/gin-gonic/gin"
)

// DomainRouteRegistrar is an interface for any domain that wants to register routes
type DomainRouteRegistrar interface {
	RegisterRoutes(router *gin.RouterGroup)
}

// Registry manages all domain route registrars
type Registry struct {
	registrars []DomainRouteRegistrar
}

// NewRegistry creates a new routes registry
func NewRegistry() *Registry {
	return &Registry{
		registrars: make([]DomainRouteRegistrar, 0),
	}
}

// Add adds a domain route registrar to the registry
func (r *Registry) Add(registrar DomainRouteRegistrar) {
	r.registrars = append(r.registrars, registrar)
}

// RegisterAll registers all domain routes to the main router
func (r *Registry) RegisterAll(router *gin.Engine) {
	rootGroup := router.Group("")
	for _, registrar := range r.registrars {
		registrar.RegisterRoutes(rootGroup)
	}
}