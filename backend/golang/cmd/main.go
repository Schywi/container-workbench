package main

import (
	"go_fullstack/internals"
  "log"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
  _,err := internals.InitDB()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	//initialize config
	app := internals.Config{Router: router}

	//routes
	app.Routes()

	router.Run(":8080")
}