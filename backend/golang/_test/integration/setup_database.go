// integration/setup.go
package integration

import (
	"database/sql"
	"fmt"
    "context"
	"time"
	"os"
	
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/uptrace/bun/driver/pgdriver"

    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
   

)

var DatabaseUrl string
// return error for error handling
func SetupDatabaseRedis() (string, testcontainers.Container){
    ctx := context.Background()
    req := testcontainers.ContainerRequest{
        Image:        "redis:latest",
        ExposedPorts: []string{"6379/tcp"},
        WaitingFor:   wait.ForLog("Ready to accept connections"),
    }
    redisC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    log.Info().Msg("SetupDatabaseRedis-redisC")
    if err != nil {
        log.Fatal().Err(err).Msg("Could not start redis")
    }
     
    endpoint, err := redisC.Endpoint(ctx , "")
    if err != nil {
        log.Fatal().Err(err).Msg("Could not get endpoint")
    }
    log.Info().Msg("SetupDatabaseRedis-output")
    return endpoint,redisC
}

func TeardownDatabaseRedis(redisC testcontainers.Container) {
    ctx := context.Background()
    if err := redisC.Terminate(ctx); err != nil {
        log.Fatal().Err(err).Msg("Could not stop redis")
    }
}


func SetupDatabasePg() (*dockertest.Pool, *dockertest.Resource, error) {

	zerolog.SetGlobalLevel(zerolog.DebugLevel)
    // for production use InfoLevel
    log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

    log.Info().Msg("setupDockerDB-input")
    pool, err := dockertest.NewPool("")
    if err != nil {
		log.Fatal().Err(err).Msg("Could not construct pool")
        return nil, nil, err
    }

    err = pool.Client.Ping()
    if err != nil {
		log.Fatal().Err(err).Msg("Could not connect to Docker")
        return nil, nil, err
    }

    resource, err := pool.RunWithOptions(&dockertest.RunOptions{
        Repository: "postgres",
        Tag:        "11",
        Env: []string{
            "POSTGRES_PASSWORD=secret",
            "POSTGRES_USER=user_name",
            "POSTGRES_DB=dbname",
            "listen_addresses = '*'",
        },
    }, func(config *docker.HostConfig) {
        config.AutoRemove = true
        config.RestartPolicy = docker.RestartPolicy{Name: "no"}
    })
    if err != nil {
		log.Fatal().Err(err).Msg("Could not start resource")
        return nil, nil, err
    }

    hostAndPort := resource.GetHostPort("5432/tcp")
    DatabaseUrl = fmt.Sprintf("postgres://user_name:secret@%s/dbname?sslmode=disable", hostAndPort)
    log.Info().Str("databaseUrl", DatabaseUrl).Msg("Connecting to database")

	resource.Expire(120)
    pool.MaxWait = 120 * time.Second
    err = pool.Retry(func() error {
        sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(DatabaseUrl)))
        return sqldb.Ping()
    })
    if err != nil {
		log.Fatal().Err(err).Msg("Could not connect to docker")
        return nil, nil, err
    }

    return pool, resource, nil
}

func TeardownDatabase(pool *dockertest.Pool, resource *dockertest.Resource) {
    if err := pool.Purge(resource); err != nil {
		log.Fatal().Err(err).Msg("Could not purge resource")
	}
}
