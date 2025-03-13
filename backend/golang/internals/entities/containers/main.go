
package containers
import (
    "log"
	"time"
	"context"
    
  "github.com/go-playground/validator/v10"
   "github.com/uptrace/bun"
  
   "go_fullstack/internals/cmd"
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
		(*ContainerAvailability)(nil),
		(*ContainerSessions)(nil),
		(*ExcalidrawSessionData)(nil),
	)
	 

	kn, err := knative.NewKnativeClient()
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}
	return sqlite, kn
}

// initializeComponents initializes application components.
func initializeComponents(sqlite *bun.DB, kn *knative.KnativeClient, v *validator.Validate) (*Module) {
	containerRepo := NewRepository(sqlite, kn, v)
	containerService := NewService(containerRepo)
	containerHandler := NewModule(containerService, serverTimeout, v)

	return containerHandler
}

// initializeServer initializes and starts the HTTP server.
func initializeServer(containerHandler *Module) {
	srv := cmd.NewServer(serverTimeout)
	registry := cmd.NewRegistry()
	registry.Add(containerHandler)
	registry.RegisterAll(srv.Router())
	srv.Start(serverPort)
}
