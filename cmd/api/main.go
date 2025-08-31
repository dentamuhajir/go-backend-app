package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/config"
	"github.com/dentamuhajir/go-backend-app/internal/handler"
	"github.com/dentamuhajir/go-backend-app/internal/middleware"
	"github.com/dentamuhajir/go-backend-app/internal/migration"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func main() {

	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		slog.Info("Cannot coonect to Redis: %v", err)
	} else {
		fmt.Println("Redis is connected")
	}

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

	r.POST("set-redis/:id", func(c *gin.Context) {
		userID := c.Param("id")
		var body struct {
			Name string `json:"name"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Context timeout 2 detik
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// Simpan ke Redis dengan TTL 30 detik
		err := rdb.Set(ctx, "user:"+userID, body.Name, 30*time.Second).Err()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "User tersimpan di cache",
		})
	})

	r.GET("get-redis/:id", func(c *gin.Context) {
		userID := c.Param("id")

		// Context timeout 2 detik
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// Ambil dari Redis
		val, err := rdb.Get(ctx, "user:"+userID).Result()
		if err == redis.Nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan di cache"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":   userID,
			"name": val,
		})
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
