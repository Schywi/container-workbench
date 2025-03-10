
package containers
import (
    "log"
	"time"
    
  
  
   "go_fullstack/internals/cmd"
   "go_fullstack/internals/entities/knative"
  "go_fullstack/internals/toRefactor/infra"
)

const (
	serverTimeout = 10 * time.Second
	serverPort    = "8080"
)

func main() {
	db := infra.InitDB()
	knClient, err := knative.NewKnativeClient()
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}

	// Initialize the container repository.
	containerRepo := NewContainerRepository(db,knClient)  
	containerService := NewService(containerRepo)
	containerHandler := NewModule(containerService, int(serverTimeout.Seconds()))


	// Initialize the server
	srv := cmd.NewServer(serverTimeout)
	// Initialize the routes registry
	registry := cmd.NewRegistry()
	registry.Add(containerHandler)
	registry.RegisterAll(srv.Router())
	srv.Start(serverPort)
}
