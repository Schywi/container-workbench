package backend

import (
	"context"
	"log"
	"time"
	"strings"
    "io"


	"path/filepath"
	"os"

	"testing"

	//"github.com/stretchr/testify/assert"
	//"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	absTestPath = "./k6.js"
)

func setupPostgres() (*postgres.PostgresContainer){
	ctx := context.Background()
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

func setupBackend(pgUrl string , redisUrl string) (testcontainers.Container) {
	ctx := context.Background()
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
				"PG_URL_STRING": pgUrl, 
				"REDIS_URL_STRING": redisUrl,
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

const (
	k3sManifests = "/var/lib/rancher/k3s/server/manifests/"
)
func setupK6(backend testcontainers.Container) (testcontainers.Container) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	backendIP, err := backend.ContainerIP(ctx)
	if err != nil {
		log.Fatalf("failed to container IP: %s", err)
	}

	// create a container with the backend application that will be the target
	// for the test script that runs in the k6 container
	gcr := testcontainers.GenericContainerRequest{
		ProviderType: testcontainers.ProviderDocker,
		ContainerRequest: testcontainers.ContainerRequest{
			Image: "grafana/k6:latest-with-browser",
			ExposedPorts: []string{
				"6565",
			},
			Env: map[string]string{
				"URL": backendIP,
			},
			WaitingFor: wait.ForExposedPort(),
		},
		Started: true,
	}
	k6, err := testcontainers.GenericContainer(ctx, gcr)
	if err != nil {
		log.Fatalf("failed to load container: %s", err)
	}
	path,err := filepath.Abs("./")
	log.Printf("Current directory absolute path: %s", path)
	if err != nil {
		log.Fatalf("failed to start absolute path: %s", err)
	}
	// as the container is started, we can create the directory first
	//_, _, err = k6.Exec(ctx, []string{"mkdir", "-p", "/scripts"})
	//if err != nil {
	//	log.Fatal(err)
	//}
	
	targetManifestPath := filepath.Join(k3sManifests, filepath.Base(path))
	err = k6.CopyDirToContainer(ctx, path, targetManifestPath, 0o700)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	k6container = k6
	return k6
}



func setupRedis() (*redis.RedisContainer){
	ctx := context.Background()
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
 
var k6container testcontainers.Container

func execCommandAndValidateOutput(t *testing.T, ctx context.Context, k testcontainers.Container, args []string) {
	count, data, err := k.Exec(ctx, args)
    if err != nil {
        t.Fatalf("Failed to execute command: %v", err)
    }
	output, err := io.ReadAll(data)
	if err != nil {
        t.Fatalf("Failed to read command output: %v", err)
    }
	result := string(output)
	t.Logf("Command result %s",output)
	if strings.Contains(result, "error") || strings.Contains(result, "invalid") {
            t.Errorf("Error found in kubectl apply result")
    }
   
    t.Logf("Executed command: %v\nOutput count: %d\nOutput: %s\n", args, count, result)
}
func TestK6Htmx(t *testing.T) {
 
  cApply := []string{"k6", "run", "script.js"}
  ctx := context.Background()
  execCommandAndValidateOutput(t,ctx,k6container,cApply)
  time.Sleep(240*time.Second)
  t.Run("Should run tests without erros", func(t *testing.T) {
	assert.True(t,false)
	if k6container == nil {
		t.Error("k6container not instantiated")
	}
  })

}

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pgContainer := setupPostgres()
	time.Sleep(20*time.Second)
	log.Print("Pg setup")
    redisContainer := setupRedis()
	time.Sleep(20*time.Second)
	log.Print("Redis setup")
	// explicitly set sslmode=disable because the container is not configured to use TLS
    pgURL, err := pgContainer.ConnectionString(ctx,"sslmode=disable", "application_name=test")
	log.Printf("Pg url %s", pgURL)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}
	redisURL, err  := redisContainer.ConnectionString(ctx)
	log.Printf("Redis url %s", redisURL)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}

	backend := setupBackend(pgURL,redisURL)
	time.Sleep(30*time.Second)
	log.Printf("Backend Setup")
	k6 := setupK6(backend)
	log.Printf("K6 Setup")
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
