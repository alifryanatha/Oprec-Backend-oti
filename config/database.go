package config

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"oprec-backend-oti/models"
)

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
			return nil, errors.New("DATABASE_URL belum diatur")
		}
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	}

	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Item{}); err != nil {
		return nil, fmt.Errorf("gagal migrasi database: %w", err)
	}

	if err := seedAdmin(db); err != nil {
		return nil, fmt.Errorf("gagal menyiapkan akun admin: %w", err)
	}

	return db, nil
}

func seedAdmin(db *gorm.DB) error {
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminEmail == "" || adminPass == "" {
		return nil
	}

	var existing models.User
	err := db.Where("email = ?", adminEmail).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := models.User{
		Name:     "Admin",
		Email:    adminEmail,
		Password: string(hashed),
		Role:     "admin",
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	log.Println("Akun admin berhasil disiapkan:", adminEmail)
	return nil
}
