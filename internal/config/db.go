package config

import (
	"fmt"
	"log"
	"os"

	"ecommerce-backend-go/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("Connected to the database successfully")

	// Auto Migrate the schemas
	err = db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Receipt{},
		&models.ReceiptItem{},
	)
	if err != nil {
		log.Fatalf("Failed to auto migrate database schemas: %v", err)
	}

	DB = db
}
