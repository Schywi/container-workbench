package internals

import (
	"log"
	"os"
    "fmt"
    "path/filepath"

	"github.com/joho/godotenv"
)


// GetEnvVariable retrieves the environment variable from the OS or loads it from the .env file if not found.
func GetEnvVariable() (string,string) {
    environment := os.Getenv("ENVIRONMENT")
    var pg, redis string
    fmt.Println("GetEnvVariable-currentEnviroment", environment)
    switch environment {
    case "local": // need to set manually , use set (cmd), export (shell) , #env(powershell)
        loadEnvFile()
        pg = os.Getenv("PG_URL_STRING");
        redis = os.Getenv("REDIS_URL_STRING");
    case "test":
        pg = os.Getenv("PG_URL_STRING");
        redis = os.Getenv("REDIS_URL_STRING");
    case "dev", "prod":
        pg = buildPostgresURL()
        redis = buildRedisURL()
    default:
        log.Fatalf("Unknown environment: %s", environment)
    }
    if pg == "" || redis == "" {
        log.Fatalf("Database Url string not set: %s", environment)
    }
    return pg,redis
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

func buildRedisURL() string {
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
    redisUser := os.Getenv("REDIS_USER")

	redisURL := fmt.Sprintf("redis://%s:%s@%s:%s", redisUser, redisPassword, redisHost, redisPort)
	log.Printf("Redis URL: %s", redisURL)
	return redisURL
}

// loadEnvFile loads environment variables from the .env file located at a specific path.
func loadEnvFile() {
    pwd, err := os.Getwd()
    if err != nil {
        log.Fatalf("Error getting current working directory: %v", err)
    }

    envPath := filepath.Join(pwd, "./.env")
    if err := godotenv.Load(envPath); err != nil {
        log.Fatalf("Error loading .env file: %v", err)
    }
}