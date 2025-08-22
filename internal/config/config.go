package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret         string
	JWTExpirationHour int
}

var AppConfig Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env vars")
	}

	jwtExpirationHour, _ := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))

	AppConfig = Config{
		JWTSecret:         os.Getenv("JWT_SECRET"),
		JWTExpirationHour: jwtExpirationHour,
	}
}

