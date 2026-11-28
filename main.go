package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"oprec-backend-oti/config"
	"oprec-backend-oti/handlers"
	"oprec-backend-oti/middleware"
	"oprec-backend-oti/repositories"
	"oprec-backend-oti/response"
	"oprec-backend-oti/services"
)

func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatalf("Gagal mengatur trusted proxies: %v", err)
	}
	r.Use(middleware.CORSMiddleware())

	userRepo := repositories.NewUserRepository(db)
	itemRepo := repositories.NewItemRepository(db)

	authService := services.NewAuthService(userRepo, jwtSecret)
	itemService := services.NewItemService(itemRepo)

	authHandler := handlers.NewAuthHandler(authService)
	itemHandler := handlers.NewItemHandler(itemService)

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			response.Error(c, response.Internal(err))
			return
		}
		response.Success(c, http.StatusOK, "server berjalan dengan baik", gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api")
	{
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		protected := api.Group("")
		protected.Use(middleware.AuthRequired(jwtSecret))
		{
			protected.GET("/auth/me", authHandler.Me)

			protected.POST("/items", itemHandler.Create)
			protected.GET("/items", itemHandler.GetAll)
			protected.GET("/items/:id", itemHandler.GetByID)
			protected.PUT("/items/:id", itemHandler.Update)
			protected.DELETE("/items/:id", itemHandler.Delete)

			admin := protected.Group("/admin")
			admin.Use(middleware.AdminOnly())
			{
				admin.GET("/users", authHandler.ListUsers)
			}
		}
	}

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, response.NotFound("endpoint tidak ditemukan"))
	})

	return r
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment variable sistem")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET wajib diatur di .env atau environment variable")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Inisialisasi database gagal: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := SetupRouter(db, jwtSecret)
	log.Printf("Server berjalan di http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
