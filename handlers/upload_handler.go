// upi-backend/handlers/upload_handler.go
package handlers

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"upi-backend/models"
	services "upi-backend/service"

	"github.com/gofiber/fiber/v2"
)


// ========== UPLOAD HANDLER ==========
func UploadHandler(db *sql.DB, hub *services.Hub) fiber.Handler {
	return func(c *fiber.Ctx) error {
		title := c.FormValue("title")
		UserID := c.FormValue("user_id")

		if title == "" || UserID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title and user_id required"})
		}

		file, err := c.FormFile("image")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "image required"})
		}

		// generate nama file unik
		fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
		savePath := filepath.Join("uploads", fileName)

		// ambil existing record
		var existingID int
		var oldImageURL sql.NullString
		err = db.QueryRow("SELECT id, image_url FROM items WHERE user_id=$1", UserID).Scan(&existingID, &oldImageURL)

		// simpan file baru dulu
		if err := c.SaveFile(file, savePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save file"})
		}
		imageURL := fmt.Sprintf("http://%s/uploads/%s", c.Hostname(), fileName)

		// hapus file lama kalau ada
		if err == nil && oldImageURL.Valid && oldImageURL.String != "" {
			oldFile := filepath.Join("uploads", filepath.Base(oldImageURL.String))
			if err := os.Remove(oldFile); err != nil {
				fmt.Println("Warning: gagal hapus file lama:", oldFile, err)
			}
		}

		// insert atau update DB
		if err == sql.ErrNoRows {
			if err := db.QueryRow(
				"INSERT INTO items (title, image_url, user_id) VALUES ($1,$2,$3) RETURNING id",
				title, imageURL, UserID,
			).Scan(&existingID); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save to database"})
			}
		} else if err == nil {
			_, err := db.Exec("UPDATE items SET title=$1, image_url=$2 WHERE id=$3", title, imageURL, existingID)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update database"})
			}
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database query failed"})
		}

		// broadcast
		hub.Broadcast(fiber.Map{"type": "item_saved", "data": models.Item{
			ID:       existingID,
			Title:    title,
			ImageURL: imageURL,
			UserID:   UserID,
		}})

		return c.Status(fiber.StatusCreated).JSON(models.Item{
			ID:       existingID,
			Title:    title,
			ImageURL: imageURL,
			UserID:   UserID,
		})
	}
}


// ========== GET ITEMS BY USER ==========
func GetItemsByUserHandler(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userId := c.Params("userId")
		if userId == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "userId required"})
		}

		rows, err := db.Query("SELECT id, title, image_url, user_id FROM items WHERE user_id=$1", userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to query database"})
		}
		defer rows.Close()

		items := []map[string]interface{}{}
		for rows.Next() {
			var id int
			var title, imageURL, userID string
			if err := rows.Scan(&id, &title, &imageURL, &userID); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "scan error"})
			}
			items = append(items, fiber.Map{
				"id":        id,
				"title":     title,
				"image_url": imageURL,
				"user_id":   userID,
			})
		}

		return c.JSON(items)
	}
}
func SendMessageHandler(db *sql.DB, hub *services.Hub) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.FormValue("user_id")
		senderID := c.FormValue("sender_id")
		senderName := c.FormValue("sender_name")
		content := c.FormValue("content")

		if userID == "" || senderID == "" || senderName == "" || content == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "all fields required"})
		}

		var id int
		err := db.QueryRow(
			"INSERT INTO messages (user_id, sender_id, sender_name, content) VALUES ($1,$2,$3,$4) RETURNING id",
			userID, senderID, senderName, content,
		).Scan(&id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to insert message"})
		}

		msg := map[string]interface{}{
			"type": "new_message",
			"data": models.Message{
				ID:         id,
				UserID:     userID,
				SenderID:   senderID,
				SenderName: senderName,
				Content:    content,
			},
		}

		hub.Broadcast(msg)
		return c.Status(fiber.StatusCreated).JSON(msg["data"])
	}
}
func GetMessagesByUserHandler(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Params("userId")
		if userID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "userId required"})
		}

		rows, err := db.Query("SELECT id, user_id, sender_id, sender_name, content FROM messages WHERE user_id=$1 ORDER BY id DESC", userID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to query database"})
		}
		defer rows.Close()

		messages := []models.Message{}
		for rows.Next() {
			var m models.Message
			if err := rows.Scan(&m.ID, &m.UserID, &m.SenderID, &m.SenderName, &m.Content); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "scan error"})
			}
			messages = append(messages, m)
		}

		return c.JSON(messages)
	}
}
