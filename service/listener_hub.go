package services

import (
	"database/sql"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"
)

func ListenNotifications(db *sql.DB, hub *Hub) {
	connStr := "postgres://superuser:FazaGanteng123@localhost:5432/upistars_data?sslmode=disable"
	listener := pq.NewListener(connStr, 10*time.Second, time.Minute, nil)

	// dengarkan kedua channel
	for _, ch := range []string{"items_channel", "ngl_channel"} {
		if err := listener.Listen(ch); err != nil {
			log.Fatal("Failed to LISTEN on", ch, ":", err)
		}
	}
	log.Println("Listening for notifications on items_channel & ngl_channel...")

	for {
		select {
		case n := <-listener.Notify:
			if n == nil { continue }
			log.Printf("Notify on %s: %s\n", n.Channel, n.Extra)

			msgType := "db_update"
			if n.Channel == "ngl_channel" {
				msgType = "ngl_update"
			}

			hub.Broadcast(fiber.Map{
				"type": msgType,
				"data": n.Extra, // string JSON dari trigger
			})
		}
	}
}