
package main
import (
    "log"
	"time"
	"context"
	"os"

  "github.com/go-playground/validator/v10"
   "github.com/uptrace/bun"
  
   
   crs "github.com/Schywi/artisy/internals/entities/containers"
   "github.com/Schywi/artisy/internals/cmd"
   "github.com/Schywi/artisy/internals/infra/db" 
   "github.com/Schywi/artisy/internals/infra/minio" 
   "github.com/Schywi/artisy/internals/infra/knative" 
)

const (
	serverTimeout = 10 * time.Minute
	serverPort    = "8080"
)

func main() {
	sqlite, kn , client := initializeInfra()
	v := validator.New()
	route:= initializeComponents(sqlite,kn,v,client)
	initializeServer(route)
}


// initializeInfra initializes infrastructure-related components.
func initializeInfra() (*bun.DB, *knative.KnativeClient , *minio.Client ) {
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
	//kn, err := knative.NewKnativeClient()
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}
	 
	//containerID,err := kn.GenerateKnativeServiceName(knative.ArtPod)
	serviceURL := os.Getenv("EXCALIDRAW_SERVICE_URL")  
	if serviceURL == ""{
		serviceURL = "http://localhost:5174/"
	}
	availableContainer := &crs.ContainerAvailability{
					ContainerID: "containerID",
					Status:      crs.StatusAvailable,
					ServiceURL: serviceURL ,
				}
	_, err = sqlite.NewInsert().Model(availableContainer).Exec(ctx)

	 
	inEndpoint :=  os.Getenv("MINIO_INTERNAL_ENDPOINT")  
	exEndpoint :=  os.Getenv("MINIO_INTERNAL_ENDPOINT") 
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY") 
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY") 
	if (inEndpoint == "" && accessKeyID ==""&& secretAccessKey=="") {
		inEndpoint = "localhost:9000"
		accessKeyID = "minioadmin"
	    secretAccessKey = "minioadmin"
	}
	  
	useSSL := false
	client, err := minio.NewClient(inEndpoint,exEndpoint, accessKeyID, secretAccessKey, useSSL)
	kn := &knative.KnativeClient{}

	return sqlite, kn , client
}

// initializeComponents initializes application components.
func initializeComponents(sqlite *bun.DB, kn *knative.KnativeClient, v *validator.Validate , client *minio.Client) (*crs.Module) {
	containerRepo := crs.NewRepository(sqlite, kn, v, client)
	usecase := crs.NewUsecase()
	containerService := crs.NewService(containerRepo,usecase)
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
