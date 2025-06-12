package containers

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"os"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"

	"log"
		"github.com/gin-contrib/sessions"
	 
		"github.com/gin-contrib/sessions/redis"
		"github.com/google/uuid"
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

	// Create Redis store instead of cookie store
	store, err := m.createRedisStore()
	if err != nil {
		log.Fatalf("Failed to create Redis store: %v", err)
	}

	// Configure session options (same as before)
	store.Options(sessions.Options{
		Path:     "/",                       // Cookie accessible from all paths
		HttpOnly: true,                      // Prevents JavaScript access to the cookie (security)
		SameSite: http.SameSiteLaxMode,      // Or http.SameSiteStrictMode for stronger CSRF protection
		Secure:   false,                     // Set to true in production if using HTTPS!
		MaxAge:   60 * 60 * 24 * 30,        // 30 days
	})

	router.Use(sessions.Sessions("session_id", store))  
        router.Use(sessionMiddleware())
		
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


func (m *Module) createRedisStore() (sessions.Store, error) {
    redisAddr := os.Getenv("REDIS_ADDR")
    if redisAddr == "" {
        redisAddr = "localhost:6379" // Fallback
    }

   // redisPassword := os.Getenv("REDIS_PASSWORD")
    // Will now get "redis123" from the secret

    store, err := redis.NewStore(
        10,                // maxIdle
        "tcp",             // network
        redisAddr,         // address
		"",     // password (now from secret)
        "",     // password (now from secret)
        []byte("super-secret-session-key-replace-me-in-prod"),
    )
    
    return store, err
}

// sessionMiddleware ensures a session ID is present for each request
func sessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		sessionID := session.Get("id") // Get the session ID that we stored

		if sessionID == nil {
			// If no session ID exists (new user/browser), create one
			newID := uuid.New().String()
			session.Set("id", newID) // Store the UUID in the session
			err := session.Save()   
			if err != nil {
				log.Printf("Failed to save session: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
				c.Abort()
				return
			}
			// Save the session, which sends the Set-Cookie header
			log.Printf("New session created: %s", newID)
			c.Set("sessionID", newID) // Also set in Gin context for easy access in handlers
		} else {
			// If session ID exists, use it
			log.Printf("Existing session: %s", sessionID)
			c.Set("sessionID", sessionID.(string)) // Store in Gin context for easy access
		}
		c.Next()
	}
}

// Handler returns the session handler for external use.
func (m *Module) Handler() Handler {
	return m.handler
}
