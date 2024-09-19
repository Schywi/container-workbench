package internals

import (
	"log"
	"os"
    "path/filepath"

	"github.com/joho/godotenv"
)


// GetEnvVariable retrieves the environment variable from the OS or loads it from the .env file if not found.
func GetEnvVariable(key string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    log.Printf("Environment variable %s not set", key)

    loadEnvFile()
    value := os.Getenv(key)
    if value == "" {
        log.Fatalf("Environment variable %s not set", key)
    }

    return value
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