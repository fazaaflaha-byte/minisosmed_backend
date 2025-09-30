package database

import (
	"log"

	"upi-backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&models.Item{}, &models.Message{}); err != nil {
		log.Fatal("Migration failed:", err)
	}
	log.Println("Migration success ✅")
}
