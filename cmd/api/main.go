package main

import (
	"fmt"
	"log"

	"github.com/dentamuhajir/go-backend-app/internal/config"
	"github.com/dentamuhajir/go-backend-app/internal/handler"
	"github.com/dentamuhajir/go-backend-app/internal/migration"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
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

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)
	r := gin.Default()
	authHandler.RegisterRoutes(r)
	r.Run(":8080")

	// Auto migrate the User model
	//db.AutoMigrate(&User{})

	// // Create a new user
	// db.Create(&User{Name: "Denta", Email: "denta@example.com"})

}
