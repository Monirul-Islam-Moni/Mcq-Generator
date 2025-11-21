package main

import (
	"MCQGENERATOR/internal/config"
	"MCQGENERATOR/internal/router"
	"log"
)

func main() {
	config.Load()
	r := router.SetupRouter()

	log.Println("Server running on port 8080...")
	r.Run(":8080")
}
