package database

import (
	"log"

	"shopping-cart-backend/models"

	"github.com/jinzhu/gorm"
	_ "modernc.org/sqlite"
)

var DB *gorm.DB

// InitDB initializes the database connection and migrates the schema
func InitDB() {
	var err error
	// Use in-memory database to avoid CGO issues
	DB, err = gorm.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Enable GORM logging
	DB.LogMode(true)

	// Auto migrate the schema
	DB.AutoMigrate(
		&models.User{},
		&models.Item{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)

	// Seed some initial data
	seedData()

	log.Println("Database initialized successfully")
}

// seedData adds some initial items to the database
func seedData() {
	var count int
	DB.Model(&models.Item{}).Count(&count)

	if count == 0 {
		items := []models.Item{
			{
				Name:        "Laptop",
				Description: "High-performance laptop for work and gaming",
				Price:       999.99,
			},
			{
				Name:        "Smartphone",
				Description: "Latest smartphone with advanced features",
				Price:       699.99,
			},
			{
				Name:        "Headphones",
				Description: "Wireless noise-canceling headphones",
				Price:       199.99,
			},
			{
				Name:        "Tablet",
				Description: "10-inch tablet perfect for entertainment",
				Price:       399.99,
			},
			{
				Name:        "Smartwatch",
				Description: "Fitness tracking smartwatch",
				Price:       299.99,
			},
			{
				Name:        "Gaming Console",
				Description: "Next-gen gaming console",
				Price:       499.99,
			},
		}

		for _, item := range items {
			DB.Create(&item)
		}

		log.Println("Initial data seeded successfully")
	}
}
