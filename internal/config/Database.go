package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Host     string
	User     string
	Password string
	DBname   string
	Port     int
	Sslmode  string
}

// Wrong approach
// func (db *Database) NewDatabase() *Database {
func NewDatabase() *Database {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	portStr := os.Getenv("DB_PORT")
	port, _ := strconv.Atoi(portStr)

	return &Database{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBname:   os.Getenv("DB_NAME"),
		Port:     port,
		Sslmode:  os.Getenv("DB_SSLMODE"),
	}
}

func (db *Database) Connect() (*gorm.DB, error) {

	// Wrong Approach
	// cfg := Database{
	// 	"localhost",
	// 	"postgres",
	// 	"Zcbsdbsdgwegwet23",
	// 	"finance_app",
	// 	5432,
	// 	"disable",
	// }

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s", db.Host, db.User, db.Password, db.DBname, db.Port, db.Sslmode)

	//fmt.Print(dsn)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}
	return database, err
}
