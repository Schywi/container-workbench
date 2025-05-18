package containers

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"os"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

// Module encapsulates the container domain functionality
type Module struct {
	handler Handler
	view    Views
}

// NewModule creates a new container module
func NewModule(service Service, timeout time.Duration, vld Validator) *Module {
	return &Module{
		handler: NewHandler(service, timeout, vld),
		view:    NewViews(service),
	}
}

// CustomCORSMiddleware allows common headers and any header that starts with "HX-".
func CustomCORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set standard CORS headers.
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173, http://localhost:5174")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		// Start with a base list of allowed headers.
		allowedHeaders := []string{"Origin", "Content-Type", "Accept"}

		// Append any headers from the request that start with "HX-"
		for header := range c.Request.Header {
			if strings.HasPrefix(header, "HX-") {
				fmt.Print("header,", header)
				allowedHeaders = append(allowedHeaders, header)
			}
		}

		// Set the dynamically built allowed headers.
		c.Writer.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))

		// Optionally, expose headers needed by HTMX.
		c.Writer.Header().Set("Access-Control-Expose-Headers", "HX-Location")

		// For preflight requests, return immediately.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RegisterRoutes implements the DomainRouteRegistrar interface
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {

	
	plat:= os.Getenv("PLATFORM_EXTERNAL_HOST")
	excl:= os.Getenv("EXCALIDRAW_EXTERNAL_HOST")
	if plat == "" || excl == "" {
		plat = "http://localhost:5173"
		excl= "http://localhost:5174"
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{plat, excl}, // Specify allowed origins
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},

		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept",
			"hx-request", "hx-trigger", "hx-trigger-name", "hx-target", "hx-current-url",

		},
		// Expose headers that HTMX might need to read from the response.
		ExposeHeaders:    []string{"HX-Location", "HX-Trigger"},
		AllowCredentials: true,

		MaxAge: 12 * time.Hour, // Cache CORS preflight requests for 12 hours
	}))

	//router.Use(CustomCORSMiddleware())
	// Optionally, add a catch-all OPTIONS route:
	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	containerRoutes := router.Group("/container")
	{
		// return json
		containerRoutes.POST("/save", m.handler.SaveExcalidrawData())
		containerRoutes.POST("/presigned-upload", m.handler.PutPresignedURL())
	
		// return html
		containerRoutes.POST("/", m.view.GetExcalidrawSession())

	}
}

// Handler returns the container handler for external use
func (m *Module) Handler() Handler {
	return m.handler
}
