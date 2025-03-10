package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	//"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/assert"
)

// dummyRegistrar implements DomainRouteRegistrar for testing.
type dummyRegistrar struct{}

func (d *dummyRegistrar) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/dummy", func(c *gin.Context) {
		c.String(http.StatusOK, "dummy")
	})
}

 
func TestRegistry_Behaviour(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Given a registry with a dummy registrar", func(t *testing.T) {
		registry := NewRegistry()
		dr := &dummyRegistrar{}
		registry.Add(dr)

		t.Run( "When the registry registers all routes on the router", func(t *testing.T) {
			router := gin.Default()
			registry.RegisterAll(router)

			t.Run("Then a GET request to /dummy should return status 200 and body 'dummy'", func(t *testing.T) {
				req, _ := http.NewRequest(http.MethodGet, "/dummy", nil)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				assert.Equal(t,http.StatusOK, w.Code )
				assert.Equal(t,"dummy", w.Body.String())
			})
		})
	})
}
 
