
package main
import (
    "log"
	"time"
	"context"
    
  "github.com/go-playground/validator/v10"
   "github.com/uptrace/bun"
  
   "go_fullstack/internals/cmd"
    crs "go_fullstack/internals/entities/containers"
   "go_fullstack/internals/infra/knative"
   "go_fullstack/internals/infra/db"
   

)

const (
	serverTimeout = 10 * time.Second
	serverPort    = "8080"
)

func main() {
	sqlite, kn := initializeInfra()
	v := validator.New()
	route:= initializeComponents(sqlite,kn,v)
	initializeServer(route)
}


// initializeInfra initializes infrastructure-related components.
func initializeInfra() (*bun.DB, *knative.KnativeClient) {
	ctx := context.Background()
	sqlite,err := db.NewSQLiteDB("file::memory:?cache=shared", true)
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}
	
	db.RegisterModels(ctx, sqlite,
		(*crs.ContainerAvailability)(nil),
		(*crs.ContainerSessions)(nil),
		(*crs.ExcalidrawSessionData)(nil),
	)
	kn, err := knative.NewKnativeClient()
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}
	 
	containerID,err := kn.GenerateKnativeServiceName(knative.ArtPod)
	availableContainer := &crs.ContainerAvailability{
					ContainerID: containerID,
					Status:      crs.StatusAvailable,
					ServiceURL:  "http://localhost:5173/",
				}
	_, err = sqlite.NewInsert().Model(availableContainer).Exec(ctx)


	return sqlite, kn
}

// initializeComponents initializes application components.
func initializeComponents(sqlite *bun.DB, kn *knative.KnativeClient, v *validator.Validate) (*crs.Module) {
	containerRepo := crs.NewRepository(sqlite, kn, v)
	containerService := crs.NewService(containerRepo)
	containerHandler := crs.NewModule(containerService, serverTimeout, v)

	return containerHandler
}

// initializeServer initializes and starts the HTTP server.
func initializeServer(containerHandler *crs.Module) {
	srv := cmd.NewServer(serverTimeout)
	router := srv.Router()
 
	registry := cmd.NewRegistry()
	registry.Add(containerHandler)
	registry.RegisterAll(router)
	srv.Start(serverPort)
}
