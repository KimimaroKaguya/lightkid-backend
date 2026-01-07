package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/routers"
)

// @title LightKid API
// @version 1.0
// @description REST API for LightKid application tracking child growth and development.
// @contact.name API Support
// @contact.email support@lightkid.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:3000
// @BasePath /api
func main() {
	// Load .env file
	godotenv.Load()

	// Connect to database
	postgres.ConnectDB()

	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Routes
	routers.SetupRoutes(app)

	// Graceful Shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := app.Listen(":3000"); err != nil {
			log.Panic(err)
		}
	}()

	log.Println("Server started on port 3000")
	<-c // Wait for signal
	log.Println("Shutting down server...")

	if err := app.Shutdown(); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// Close database connection
	sqlDB, err := postgres.DB.DB()
	if err != nil {
		log.Printf("Error getting sql.DB: %v", err)
	} else {
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		} else {
			log.Println("Database connection closed")
		}
	}

	log.Println("Server exited")
}
