package database

import (
	"fmt"
	"log"
	"os"

	"pilates-reservation-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() {
	var err error
	
	// Get database configuration from environment
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "pilates_db")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")
}

func Migrate() {
	err := DB.AutoMigrate(
		&models.Court{},
		&models.Reservation{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migrated successfully")
}

func SeedData() {
	// Check if courts already exist
	var count int64
	DB.Model(&models.Court{}).Count(&count)

	if count > 0 {
		log.Println("Courts already seeded")
		return
	}

	// Seed courts
	courts := []models.Court{
		{Name: "Court A", Capacity: 8},
		{Name: "Court B", Capacity: 10},
		{Name: "Court C", Capacity: 6},
		{Name: "Court D", Capacity: 8},
	}

	for _, court := range courts {
		DB.Create(&court)
	}

	log.Println("Courts seeded successfully")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}