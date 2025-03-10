
package containers
import (
    "log"
	"time"
    
  "github.com/go-playground/validator/v10"
  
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
	kn, err := knative.NewKnativeClient()
	v := validator.New()
	if err != nil {
		log.Fatalf("failed to initialize Knative client: %v", err)
	}

	// Initialize the container repository.
	containerRepo := NewRepository(db,kn, v)  
	containerService := NewService(containerRepo)
	containerHandler := NewModule(containerService, serverTimeout,v)


	// Initialize the server
	srv := cmd.NewServer(serverTimeout)
	// Initialize the routes registry
	registry := cmd.NewRegistry()
	registry.Add(containerHandler)
	registry.RegisterAll(srv.Router())
	srv.Start(serverPort)
}
