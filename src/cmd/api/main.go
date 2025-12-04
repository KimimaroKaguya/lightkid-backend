package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/suthep/lightkid-api/src/infra/postgres"
	"github.com/suthep/lightkid-api/src/routers"
)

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

	// Start server
	log.Fatal(app.Listen(":3000"))
}
