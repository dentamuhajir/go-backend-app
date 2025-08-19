package main

import (
	"fmt"
	"log"

	"github.com/dentamuhajir/go-backend-app/internal/config"
	"github.com/dentamuhajir/go-backend-app/internal/migration"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name  string
	Email string
}

func main() {

	dbConfig := config.NewDatabase()

	db, err := dbConfig.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	migrate := migration.Migrate(db)
	fmt.Println(migrate)

	fmt.Println("Connected")

	// Auto migrate the User model
	//db.AutoMigrate(&User{})

	// // Create a new user
	// db.Create(&User{Name: "Denta", Email: "denta@example.com"})

}
