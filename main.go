package main

import (
	"coffee-valley-api-dian/config"
	"coffee-valley-api-dian/routes"
	"log"
	"net/http"
)

func main() {
	// Initialize database
	config.ConnectDB()

	// Setup routes with CORS
	router := routes.SetupRoutes()

	// Start server API 
	log.Println("API Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
