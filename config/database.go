package config

import (
	"fmt"
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"oprec-backend-oti/models"
)

// ConnectDB membuka koneksi ke database (PostgreSQL atau SQLite) dan menjalankan migrasi tabel.
func ConnectDB() (*gorm.DB, error) {
	driver := os.Getenv("DB_DRIVER")
	dsn := os.Getenv("DATABASE_URL")

	var db *gorm.DB
	var err error

	if driver == "sqlite" {
		if dsn == "" {
			dsn = "app.db"
		}
		db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	} else {
		if dsn == "" {
			return nil, fmt.Errorf("DATABASE_URL belum diatur")
		}
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	}

	if err != nil {
		return nil, err
	}

	// AutoMigrate membuat tabel `users` dan `items` otomatis berdasarkan struct
	if err := db.AutoMigrate(&models.User{}, &models.Item{}); err != nil {
		return nil, err
	}

	seedAdmin(db)
	return db, nil
}

// seedAdmin membuat 1 akun admin awal jika belum ada di database.
func seedAdmin(db *gorm.DB) {
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminEmail == "" || adminPass == "" {
		return
	}

	var existing models.User
	if err := db.Where("email = ?", adminEmail).First(&existing).Error; err == nil {
		return // Sudah ada
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	if err != nil {
		return
	}

	admin := models.User{
		Name:     "Admin",
		Email:    adminEmail,
		Password: string(hashed),
		Role:     "admin",
	}
	if err := db.Create(&admin).Error; err == nil {
		log.Println("Akun admin berhasil disiapkan:", adminEmail)
	}
}
