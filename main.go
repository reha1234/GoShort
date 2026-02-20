package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Initialize database
	db, err := InitDatabase()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Setup Gin router
	r := gin.Default()

	// Serve static files
	r.StaticFile("/", "./static/index.html")
	r.Static("/qr", "./qr_codes")

	// API routes
	api := r.Group("/api")
	{
		api.POST("/shorten", ShortenHandler(db))
		api.GET("/stats/:code", StatsHandler(db))
	}

	// Redirect route
	r.GET("/:code", RedirectHandler(db))

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}