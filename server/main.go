package main

import (
	"log"

	"web/handlers"
	"web/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Middleware
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// API Routes
	api := r.Group("/api")
	{
		api.POST("/register", handlers.RegisterUser)
	}

	// Serve frontend
	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	log.Println("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
