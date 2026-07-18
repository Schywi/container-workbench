package containers

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Module struct {
	handler Handler
	view    Views
}

func NewModule(service Service, timeout time.Duration, vld Validator) *Module {
	return &Module{
		handler: NewHandler(service, timeout, vld),
		view:    NewViews(service),
	}
}

func CustomCORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173, http://localhost:5174")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		allowedHeaders := []string{"Origin", "Content-Type", "Accept"}
		for header := range c.Request.Header {
			if strings.HasPrefix(header, "HX-") {
				fmt.Print("header,", header)
				allowedHeaders = append(allowedHeaders, header)
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
		c.Writer.Header().Set("Access-Control-Expose-Headers", "HX-Location")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept",
			"hx-request", "hx-trigger", "hx-trigger-name", "hx-target", "hx-current-url",
		},
		ExposeHeaders:    []string{"HX-Location", "HX-Trigger"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	store, err := m.createRedisStore()
	if err != nil {
		log.Fatalf("Failed to create Redis store: %v", err)
	}

	store.Options(sessions.Options{
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		MaxAge:   60 * 60 * 24 * 30,
	})

	router.Use(sessions.Sessions("session_id", store))
	router.Use(sessionMiddleware())

	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	containerRoutes := router.Group("/container")
	{
		containerRoutes.POST("/save", m.handler.SaveSessionData())
		containerRoutes.POST("/presigned-upload", m.handler.PutPresignedURL())
		containerRoutes.POST("/", m.view.GetSession())
	}
}

func (m *Module) createRedisStore() (sessions.Store, error) {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	store, err := redis.NewStore(
		10,
		"tcp",
		redisAddr,
		"",
		"",
		[]byte("super-secret-session-key-replace-me-in-prod"),
	)

	return store, err
}

func sessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		sessionID := session.Get("id")

		if sessionID == nil {
			newID := uuid.New().String()
			session.Set("id", newID)
			err := session.Save()
			if err != nil {
				log.Printf("Failed to save session: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
				c.Abort()
				return
			}
			log.Printf("New session created: %s", newID)
			c.Set("sessionID", newID)
		} else {
			log.Printf("Existing session: %s", sessionID)
			c.Set("sessionID", sessionID.(string))
		}
		c.Next()
	}
}

func (m *Module) Handler() Handler {
	return m.handler
}
