package main

import (
	"log"

	"notion-clone/internal/config"
)

func main() {

	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer config.CloseDB()

	log.Println("Notion Clone Backend Server Started")
	log.Println("Database connection established successfully!")

	
	// select {}
}