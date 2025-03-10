package cmd

import (
	"context"
	 
	"os"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	//"go_fullstack/internals/services"
)

// Handlers holds all the HTTP handlers and their dependencies
type Handlers struct {
	//services   *services.Services
	appTimeout time.Duration
}


// NewHandlers creates a new Handlers instance
func NewHandlers(timeout time.Duration) *Handlers {
	return &Handlers{
		//services:   services, services *services.Services, 
		appTimeout: timeout,
	}
}

// render is a helper function to render templ components
func render(ctx *gin.Context, status int, template templ.Component) error {
	 
	ctx.Status(status)
	template.Render(ctx.Request.Context(), os.Stdout)
	return template.Render(ctx.Request.Context(), ctx.Writer)
}

// createTimeoutContext creates a context with timeout
func (h *Handlers) CreateTimeoutContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), h.appTimeout)
}