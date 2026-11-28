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
	"oprec-backend-oti/services"
)

// SetupRouter menyusun 3-Layered Architecture (Repository -> Service -> Handler) dan mendaftarkan route.
func SetupRouter(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.CORSMiddleware())

	// 1. Layer Repository (Database)
	userRepo := repositories.NewUserRepository(db)
	itemRepo := repositories.NewItemRepository(db)

	// 2. Layer Service (Business Logic)
	authService := services.NewAuthService(userRepo, jwtSecret)
	itemService := services.NewItemService(itemRepo)

	// 3. Layer Handler (HTTP Request & Response)
	authHandler := handlers.NewAuthHandler(authService)
	itemHandler := handlers.NewItemHandler(itemService)

	// Endpoint Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "server berjalan dengan baik",
		})
	})

	api := r.Group("/api")
	{
		// Public endpoints (Auth)
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		// Protected endpoints (wajib login / kirim token JWT)
		protected := api.Group("")
		protected.Use(middleware.AuthRequired(jwtSecret))
		{
			protected.GET("/auth/me", authHandler.Me)

			protected.POST("/items", itemHandler.Create)
			protected.GET("/items", itemHandler.GetAll)
			protected.GET("/items/:id", itemHandler.GetByID)
			protected.PUT("/items/:id", itemHandler.Update)
			protected.DELETE("/items/:id", itemHandler.Delete)

			// Khusus role admin
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminOnly())
			{
				admin.GET("/users", authHandler.ListUsers)
			}
		}
	}

	return r
}

func main() {
	// Load file .env jika ada
	_ = godotenv.Load()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET wajib diatur di .env atau environment variable")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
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
