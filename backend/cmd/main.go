package main

import (
	"log"
	"os"

	"pilates-reservation-backend/database"
	"pilates-reservation-backend/handlers"
	"pilates-reservation-backend/middleware"
	"pilates-reservation-backend/repositories"
	"pilates-reservation-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// konek ke database
	database.Connect()
	database.Migrate()
	database.SeedData()

	// Initialize repositories
	reservationRepo := repositories.NewReservationRepository(database.DB)
	courtRepo := repositories.NewCourtRepository(database.DB)

	// Initialize services
	midtransServerKey := getEnv("MIDTRANS_SERVER_KEY", "")
	if midtransServerKey == "" {
		log.Println("WARNING: MIDTRANS_SERVER_KEY is not set!")
		log.Println("Payment features will not work.")
		log.Println("Please set MIDTRANS_SERVER_KEY in .env file")
		log.Println("Get your key from: https://dashboard.midtrans.com")
	} else {
		log.Printf("Midtrans configured (Key: %s...)", midtransServerKey[:15])
	}
	
	reservationService := services.NewReservationService(reservationRepo, courtRepo, midtransServerKey)

	// Inisialisasi handlers
	reservationHandler := handlers.NewReservationHandler(reservationService)

	// Setup Gin
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Availability
		api.GET("/availability", reservationHandler.GetAvailability)

		// Courts
		api.GET("/courts", reservationHandler.GetCourts)

		// Reservations
		api.POST("/reservations", reservationHandler.CreateReservation)
		api.GET("/reservations/:id", reservationHandler.GetReservation)
		api.POST("/reservations/:id/payment", reservationHandler.UpdatePaymentStatus)

		// Payment notification from Midtrans
		api.POST("/payment/notification", reservationHandler.MidtransNotification)
	}

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}