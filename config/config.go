package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	DBUser string
	DBPass string
	DBName string
	DBHost string
	DBPort string
)

func LoadConfig() {
	_ = godotenv.Load()
	DBUser = getEnv("DB_USER", "superuser")
	DBPass = getEnv("DB_PASSWORD", "FazaGanteng123")
	DBName = getEnv("DB_NAME", "upistars_data")
	DBHost = getEnv("DB_HOST", "128.199.241.19")
	DBPort = getEnv("DB_PORT", "5432")

	log.Printf("Config loaded: DB_HOST=%s DB_NAME=%s", DBHost, DBName)
}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}