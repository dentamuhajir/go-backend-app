package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/config"
	"github.com/dentamuhajir/go-backend-app/internal/handler"
	"github.com/dentamuhajir/go-backend-app/internal/middleware"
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

	config.LoadConfig()

	dbConfig := config.NewDatabase()

	db, err := dbConfig.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	migrate := migration.Migrate(db)
	fmt.Println(migrate)

	fmt.Println("Connected")
	employmentRepo := repository.NewEmploymentRepository(db)
	propertyRepo := repository.NewPropertyRepository(db)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)
	customerRepo := repository.NewCustomerRepository(db)
	customerService := service.NewCustomerService(customerRepo)
	customerHandler := handler.NewCustomerHandler(customerService)
	loanAppRepo := repository.NewLoanApplicationRepository(db)
	loanAppService := service.NewLoanApplicationService(loanAppRepo, customerRepo, employmentRepo, propertyRepo)
	loanAppHandler := handler.NewLoanApplicationHandler(loanAppService)

	articleRepo := repository.NewArticleRepository(db)
	articleService := service.NewArticleService(articleRepo)
	articleHandler := handler.NewArticleHandler(articleService)

	r := gin.Default()

	// Public routes
	api := r.Group("/api")

	r.GET("drop-tables", func(c *gin.Context) {
		message := migration.DropTables(db)
		c.JSON(http.StatusAccepted, message)
	})
	// protected routes
	protected := r.Group("/protected")
	protected.Use(middleware.JWTAUthMiddleware(authService))

	customerHandler.RegisterRoutes(protected)
	loanAppHandler.RegisterRoutes(protected)

	// func (group *gin.RouterGroup) Group(relativePath string, handlers ...gin.HandlerFunc) *gin.RouterGroup
	// You should add param *gin.RouterGroup in RegisterRoutes because the return is *gin.ROuterGroup
	authHandler.RegisterRoutes(api)
	articleHandler.RegisterRoutes(api)

	r.Run(":8080")

	// Auto migrate the User model
	//db.AutoMigrate(&User{})

	// // Create a new user
	// db.Create(&User{Name: "Denta", Email: "denta@example.com"})

}
