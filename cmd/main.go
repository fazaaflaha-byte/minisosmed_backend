package main

import (
	"log"
	"os"
	"upi-backend/config"
	"upi-backend/database"
	"upi-backend/routes"
	services "upi-backend/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	_ "github.com/lib/pq"
)

func ensureUploadsDir() {
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		log.Fatalf("failed to create uploads dir: %v", err)
	}
}

func main() {
	// Load env/config
	config.LoadConfig()

	// Connect DB
	db := database.ConnectDB()
	defer db.Close()

	// Start WebSocket Hub
	hub := services.NewHub()
	go hub.Run()

	// Listen PostgreSQL notifications (realtime)
	go services.ListenNotifications(db, hub)

	// Ensure uploads folder ada
	ensureUploadsDir()

	// Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit: 20 * 1024 * 1024, // 20MB
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Serve static uploads
	app.Static("/uploads", "./uploads")

	// Routes
	routes.SetupRoutes(app, db, hub)

	// Start server
	addr := ":3000"
	log.Printf("Server listening at %s", addr)
	log.Fatal(app.Listen(addr))
}
