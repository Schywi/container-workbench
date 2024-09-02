package backend

import (
	"context"
	"time"
	"log"
    //"path/filepath"
	"os"

	"testing"

	//"github.com/stretchr/testify/assert"
	//"github.com/stretchr/testify/require"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/modules/k6"
	"github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"

)

const (
	absTestPath = "./k6.js"
)

func setupPostgres(ctx context.Context) (*postgres.PostgresContainer){
	
	dbName := "users"
	dbUser := "user"
	dbPassword := "password"
	
	container, err := postgres.Run(ctx,
		"docker.io/postgres:16-alpine",
	    postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	
	return container
}

func setupBackend(ctx context.Context,pgUrl string , redisUrl string) (testcontainers.Container) {
	// create a container with the backend application that will be the target
	// for the test script that runs in the k6 container
	gcr := testcontainers.GenericContainerRequest{
		ProviderType: testcontainers.ProviderDocker,
		ContainerRequest: testcontainers.ContainerRequest{
			Image: "schwyi/backend-golang",
			ExposedPorts: []string{
				"80",
			},
			Env: map[string]string{
				"PG_CONNECTION_STRING": pgUrl, 
				"REDIS_CONNECTION_STRING": redisUrl,
			},
			WaitingFor: wait.ForExposedPort(),
		},
		Started: true,
	}
	backend, err := testcontainers.GenericContainer(ctx, gcr)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	return backend
}


func setupK6(ctx context.Context , backend testcontainers.Container) (*k6.K6Container){
	backendIP, err := backend.ContainerIP(ctx)
	if err != nil {
		log.Fatalf("failed to get container IP: %s", err) // nolint:gocritic
	}

	k6, err := k6.Run(ctx,"szkiba/k6x:v0.3.1",k6.WithCache(),k6.WithTestScript(absTestPath),
		k6.SetEnvVar("URL", backendIP),
	)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	
	return k6
}

func setupRedis(ctx context.Context) (*redis.RedisContainer){
	redisContainer, err := redis.Run(ctx,
		"docker.io/redis:7",
		redis.WithSnapshotting(10, 1),
		redis.WithLogLevel(redis.LogLevelVerbose),
	)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	return redisContainer
}


func TestMain(m *testing.M) {
	ctx := context.Background()
	pgContainer := setupPostgres(ctx)
    redisContainer := setupRedis(ctx)

	// explicitly set sslmode=disable because the container is not configured to use TLS
    pgURL, err := pgContainer.ConnectionString(ctx, "sslmode=disable", "application_name=test")
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	redisURL, err  := redisContainer.ConnectionString(ctx)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}

	backend := setupBackend(ctx,pgURL,redisURL)
	k6 := setupK6(ctx,backend)
	// Clean up the container (after test end) should not be here
	defer func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
		if err := redisContainer.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
		if err := backend.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
		if err := k6.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
	}()
    
    code := m.Run()
    os.Exit(code)
}
