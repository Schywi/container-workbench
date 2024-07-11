package internals

import (
	"log"
	"os"
    "path/filepath"

	"github.com/joho/godotenv"
)

func GetEnvVariable(key string) string {
	pwd, err := os.Getwd()
    if err != nil {
        panic(err)
    }
    
    //use ../.env because main.go inside /cmd
    err = godotenv.Load(filepath.Join(pwd, "../../.env"))
    if err != nil {
        log.Fatal("Error loading .env file", err)
    }

	return os.Getenv(key)
}