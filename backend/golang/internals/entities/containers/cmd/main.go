package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/bun"

	"github.com/Schywi/containers-foundation/backend/golang/internals/cmd"
	crs "github.com/Schywi/containers-foundation/backend/golang/internals/entities/containers"
	"github.com/Schywi/containers-foundation/backend/golang/internals/infra/db"
	"github.com/Schywi/containers-foundation/backend/golang/internals/infra/knative"
	"github.com/Schywi/containers-foundation/backend/golang/internals/infra/minio"
)

const (
	serverTimeout = 10 * time.Minute
	serverPort    = "8080"
)

func main() {
	sqlite, kn, client := initializeInfra()
	v := validator.New()
	route := initializeComponents(sqlite, kn, v, client)
	initializeServer(route)
}

func initializeInfra() (*bun.DB, *knative.KnativeClient, *minio.Client) {
	ctx := context.Background()
	sqlite, err := db.NewSQLiteDB("file::memory:?cache=shared", true)
	if err != nil {
		log.Fatalf("failed to initialize sqlite db: %v", err)
	}

	db.RegisterModels(ctx, sqlite,
		(*crs.Availability)(nil),
		(*crs.Session)(nil),
		(*crs.SessionData)(nil),
	)

	serviceURL := os.Getenv("CONTAINER_SERVICE_URL")
	if serviceURL == "" {
		serviceURL = "http://localhost:5174/"
	}

	availableContainer := &crs.Availability{
		ContainerID: "container-bootstrap",
		Status:      crs.StatusAvailable,
		ServiceURL:  serviceURL,
	}
	_, err = sqlite.NewInsert().Model(availableContainer).Exec(ctx)
	if err != nil {
		log.Fatalf("failed to seed available container: %v", err)
	}

	inEndpoint := os.Getenv("MINIO_INTERNAL_ENDPOINT")
	exEndpoint := os.Getenv("MINIO_EXTERNAL_ENDPOINT")
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY")
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
	if inEndpoint == "" && accessKeyID == "" && secretAccessKey == "" {
		inEndpoint = "localhost:9000"
		accessKeyID = "minioadmin"
		secretAccessKey = "minioadmin"
	}

	client, err := minio.NewClient(inEndpoint, exEndpoint, accessKeyID, secretAccessKey, false)
	if err != nil {
		log.Fatalf("failed to initialize minio client: %v", err)
	}

	kn := &knative.KnativeClient{}
	return sqlite, kn, client
}

func initializeComponents(sqlite *bun.DB, kn *knative.KnativeClient, v *validator.Validate, client *minio.Client) *crs.Module {
	containerRepo := crs.NewRepository(sqlite, kn, v, client)
	hook := crs.NewCompletionHook()
	containerService := crs.NewService(containerRepo, hook)
	containerHandler := crs.NewModule(containerService, serverTimeout, v)
	return containerHandler
}

func initializeServer(containerHandler *crs.Module) {
	srv := cmd.NewServer(serverTimeout)
	router := srv.Router()

	registry := cmd.NewRegistry()
	registry.Add(containerHandler)
	registry.RegisterAll(router)
	srv.Start(serverPort)
}
