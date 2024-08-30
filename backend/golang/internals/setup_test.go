package internals

import (
    "testing"
	"os"
	
	"github.com/rs/zerolog/log"

    "go_fullstack/_test/integration"
	"go_fullstack/internals/infra"
    "go_fullstack/internals/dto"
)

func TestMain(m *testing.M) {
    pool, resource, err := integration.SetupDatabasePg()
    if err != nil {
       log.Fatal().Err(err).Msg("Could not connect to docker")
    }
    defer integration.TeardownDatabase(pool, resource)

    url,redisC := integration.SetupDatabaseRedis()
    log.Info().Str("url", url)
    defer integration.TeardownDatabaseRedis(redisC)
    option := &redis.Options{
		Addr: url,
	}
    infra.InitRedis(option)

    infra.InitDB(integration.DatabaseUrl)
    dto.Init()

    code := m.Run()
    os.Exit(code)
}
