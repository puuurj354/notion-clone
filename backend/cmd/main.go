package main

import (
	"log"
	"net/http"

	"notion-clone/internal/config"
	"notion-clone/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer config.CloseDB()

	r := gin.Default()
	v1 := r.Group("/api/v1") // Version group
	{
		// Auth routes
		v1.POST("/auth/register", handler.RegisterUser)
		// v1.POST("/auth/login", handler.LoginUser)
		// v1.GET("/auth/me", handler.GetMe)
	
		// v1.GET("/workspaces", handler.GetWorkspaces)
		// v1.POST("/workspaces", handler.CreateWorkspace)
	
	}

	log.Println("Notion Clone Backend Server Started")
	log.Println("Database connection established successfully!")
	log.Fatal(http.ListenAndServe(":8080", r)) // Start server
}