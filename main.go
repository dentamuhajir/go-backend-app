package main

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name  string
	Email string
}

func main() {
	dsn := "host=localhost user=postgres password=Zcbsdbsdgwegwet23 dbname=finance_app port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate the User model
	db.AutoMigrate(&User{})

	// Create a new user
	db.Create(&User{Name: "Denta", Email: "denta@example.com"})

}
