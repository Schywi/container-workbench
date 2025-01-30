package handlers_test

import (
    "testing"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

    "go_fullstack/_test/integration"
	"go_fullstack/internals/infra"
    "go_fullstack/internals/dto"
    "go_fullstack/internals"
)

var router *gin.Engine
func TestMain(m *testing.M) {
    pool, resource, err := integration.SetupDatabase()
    if err != nil {
        log.Fatal().Err(err).Msg("Could not connect to docker")
    }
    defer integration.TeardownDatabase(pool, resource)

    infra.InitDB(integration.DatabaseUrl)
    dto.Init()

    gin.SetMode(gin.TestMode)
    router = gin.Default()
	app := internals.Config{Router: router}
	app.Routes()

    code := m.Run()
    os.Exit(code)
}
