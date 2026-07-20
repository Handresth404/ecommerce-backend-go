package main

import (
	"log"

	"ecommerce-backend-go/internal/config"
	"ecommerce-backend-go/internal/routes"
	_ "ecommerce-backend-go/docs" // Import swagger docs

	"github.com/joho/godotenv"
)

// @title E-Commerce API
// @version 1.0
// @description This is a sample RESTful API for an E-commerce backend using Go and Gin.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Load environment variables from .env file (if exists, e.g., for local development)
	_ = godotenv.Load()

	// Connect to Database
	config.ConnectDB()

	// Setup Routes
	r := routes.SetupRouter()

	// Run the server
	log.Println("Server is running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
