package main

import (
	"fmt"
	"log"

	"your-service/config"
	"your-service/internal/db"
	"your-service/internal/router"
)

func main() {
	if err := config.LoadConfig(); err != nil {
		log.Fatal(err)
	}

	if err := db.InitDB(); err != nil {
		log.Fatal(err)
	}

	r := router.SetupRouter()
	fmt.Println("🚀 Starting server...")
	r.Run(config.C.App.Port)
}
