package helpers

import (
	"log"
	"os"
    "fmt"
    "path/filepath"

	"github.com/joho/godotenv"
    "github.com/redis/go-redis/v9"

    "k8s.io/client-go/tools/clientcmd"
    "k8s.io/client-go/rest"
)


// getKubeConfig loads the Kubernetes configuration based on the environment.
func GetKubeConfig() (*rest.Config, error) {
    loadEnvFile()
    env := os.Getenv("ENVIRONMENT")
   
    if env == "local" {
        kubeconfig := os.Getenv("KUBECONFIG_PATH")
        if kubeconfig == "" {
            return nil, fmt.Errorf("KUBECONFIG_PATH is required for local environment")
        }
        return clientcmd.BuildConfigFromFlags("", kubeconfig)
    }

    return rest.InClusterConfig() // Default to in-cluster config for dev/prod
}


// GetEnvVariable retrieves the environment variable from the OS or loads it from the .env file if not found.
func GetEnvVariable() (string,*redis.Options) {
    // need to fix
    loadEnvFile()
    environment := os.Getenv("ENVIRONMENT")

    var pg , rUrl string //redis
    var rOpt *redis.Options
     
    switch environment {
    case "local", "test": // need to set manually , use set (cmd), export (shell) , #env(powershell)
        pg = os.Getenv("PG_URL_STRING");
        rUrl = os.Getenv("REDIS_URL_STRING");
        opt, err := redis.ParseURL(rUrl)
        if err != nil { panic(err)}
        rOpt = opt
    case "dev", "prod":
        pg = buildPostgresURL()
        rOpt = buildRedisURL()
    default:
        log.Fatalf("Unknown environment: %s", environment)
    }
    if pg == "" || rOpt == nil {
        log.Fatalf("Database Url string not set: %s", environment)
    }
    
    return pg,rOpt
}


// buildPostgresURL constructs the PostgreSQL URL.
func buildPostgresURL() string {
	pgUser := os.Getenv("POSTGRES_USER")
	pgPassword := os.Getenv("POSTGRES_PASSWORD")
	pgHost := os.Getenv("POSTGRES_HOST")
	pgPort := os.Getenv("POSTGRES_PORT")
	pgDB := os.Getenv("POSTGRES_DB")

	pgURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", pgUser, pgPassword, pgHost, pgPort, pgDB)
	log.Printf("PostgreSQL URL: %s", pgURL)
	return pgURL
}

func buildRedisURL() *redis.Options {
	redisHost := os.Getenv("REDIS_HOST")
    redisPort := os.Getenv("REDIS_PORT")
    log.Printf("Redis URL: %s", redisHost)
    option := &redis.Options{
        Addr:	  redisHost+":"+redisPort,
        Password: "", // no password set
        DB:		  0,  // use default DB
    }
	return option
}


// loadEnvFile loads environment variables from the .env file located at a specific path.
func loadEnvFile() {
    pwd, err := os.Getwd()
    if err != nil {
        log.Fatalf("Error getting current working directory: %v", err)
    }

    envPath := filepath.Join(pwd, "../../.env")
    if err := godotenv.Load(envPath); err != nil {
        log.Fatalf("Error loading .env file: %v", err)
    }
}

