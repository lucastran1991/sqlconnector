package main

import (
	"fmt"
	"log"
	"os"

	"sqlconnector/internal/api"
	"sqlconnector/internal/db"
	"sqlconnector/internal/models"
)

func main() {
	log.Println("🚀 Starting SQL Connector API Server...")

	// Load database configuration
	db.LoadDBConfigFromFile("../../postgres.config")
	dbConn, err := db.Connect()
	if err != nil {
		log.Fatalf("❌ Failed to connect to the database: %v", err)
	}
	defer dbConn.Close()
	log.Println("✅ Database connected successfully")

	// Load model mappings
	err = models.LoadFieldMappings("../../Schema/models_map.json")
	if err != nil {
		log.Fatalf("❌ Failed to load field mappings: %v", err)
	}
	log.Println("✅ Model mappings loaded successfully")

	// Create API handler
	handler := &api.Handler{
		DB: dbConn,
	}

	// Setup router
	router := api.SetupRouter(handler)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("🌐 Server starting on port %s", port)
	log.Println("📚 API Documentation:")
	log.Println("   GET  /health              - Health check")
	log.Println("   GET  /api/v1/models       - List all models")
	log.Println("   GET  /api/v1/model/:name  - Get model info")
	log.Println("   POST /api/v1/find         - Find records (READ)")
	log.Println("   POST /api/v1/create       - Create record (CREATE)")
	log.Println("   POST /api/v1/update       - Update record (UPDATE)")
	log.Println("   POST /api/v1/delete       - Delete record (DELETE)")
	log.Println("")
	log.Printf("✨ Server is ready at http://localhost:%s", port)

	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
