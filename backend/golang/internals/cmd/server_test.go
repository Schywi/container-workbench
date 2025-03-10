package cmd

import (
	"testing"
	"time"
	"io"
	"net/http"
	"os"
	"syscall"
 
 
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
 

 
func TestServer_Behaviour(t *testing.T) {
	t.Run("Given a new server with a 5-second timeout", func(t *testing.T) {
		s := NewServer(5 * time.Second)

		t.Run( "When Router is called", func(t *testing.T) {
			router := s.Router()

			t.Run("Then the router should be a valid Gin engine", func(t *testing.T) {
				require.NotNil(t, router)
				require.IsType(t, &gin.Engine{}, router)
			})
		})
	})
}

  


func TestServerStart(t *testing.T) {
        port := "8081"
        timeout := 5 * time.Second
        server := NewServer(timeout)

        server.Router().GET("/test", func(c *gin.Context) {
                c.String(http.StatusOK, "test response")
        })

        t.Run("Given: A server instance is created", func(t *testing.T) {
                go server.Start(port)
                time.Sleep(1 * time.Second)

                t.Run("When: A request is made to the test route", func(t *testing.T) {
                        resp, err := http.Get("http://localhost:" + port + "/test")
                        require.NoError(t, err)
                        defer resp.Body.Close()

                        t.Run("Then: The server should respond with the correct status and body", func(t *testing.T) {
                                assert.Equal(t, http.StatusOK, resp.StatusCode)

                                body, err := io.ReadAll(resp.Body)
                                require.NoError(t, err)

                                assert.Equal(t, "test response", string(body))
                        })
                })

                t.Run("When: A graceful shutdown is triggered", func(t *testing.T) {
                        process, err := os.FindProcess(os.Getpid())
                        require.NoError(t, err)

                        err = process.Signal(syscall.SIGINT)
                        require.NoError(t, err)

                        time.Sleep(1 * time.Second)

                        t.Run("Then: The server should no longer respond", func(t *testing.T) {
                                _, err := http.Get("http://localhost:" + port + "/test")
                                assert.Error(t, err)
                        })
                })
        })
}

 