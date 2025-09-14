package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI string
	DBName   string

	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
}

var AppConfig *Config

func LoadConfig() {
	_ = godotenv.Load()

	AppConfig = &Config{
		MongoURI: getEnv("MONGO_URI", ""),
		DBName:   getEnv("DB_NAME", ""),
		SMTPHost: getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
	}

	if AppConfig.MongoURI == "" || AppConfig.SMTPUser == "" || AppConfig.SMTPPass == "" {
		log.Fatal("❌ Please check your .env variables")
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
