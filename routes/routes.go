package routes

import (
	"database/sql"
	"upi-backend/handlers"
	services "upi-backend/service"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, db *sql.DB, hub *services.Hub) {
	// Upload endpoint
	app.Post("/upload", handlers.UploadHandler(db, hub))
	app.Get("/items/:userId", handlers.GetItemsByUserHandler(db))

	// ngl
	app.Post("/messages", handlers.SendMessageHandler(db, hub))
	app.Get("/messages/:userId", handlers.GetMessagesByUserHandler(db))



	// WebSocket endpoint
	app.Use("/ws", handlers.WSUpgraderGuard())
	app.Get("/ws", handlers.WSHandler(hub))
	app.Get("/", func(c *fiber.Ctx) error {
	    return c.SendString("API UPI Stars aktif 🚀")
	})

}
