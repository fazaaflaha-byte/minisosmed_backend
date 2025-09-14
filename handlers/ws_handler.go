package handlers

import (
	"log"
	services "upi-backend/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

func WSUpgraderGuard() fiber.Handler {
	// hanya upgrade kalau benar-benar WebSocket
	return func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	}
}

func WSHandler(hub *services.Hub) fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		// register client
		hub.Register(c)
		defer hub.Unregister(c)

		// opsional: baca pesan dari client (tidak dipakai di contoh ini)
		for {
			mt, data, err := c.ReadMessage()
			if err != nil {
				log.Println("ws read:", err)
				break
			}
			// echo balik kalau mau
			if err := c.WriteMessage(mt, data); err != nil {
				log.Println("ws write:", err)
				break
			}
		}
	})
}
