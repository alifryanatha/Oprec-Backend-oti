package repositories

import (
	"strings"

	"gorm.io/gorm"

	"oprec-backend-oti/models"
)

type ItemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) Create(item *models.Item) error {
	return r.db.Create(item).Error
}

// FindAll mengambil daftar item. Semua filter memakai parameterized query (?) sehingga anti SQL Injection.
func (r *ItemRepository) FindAll(userID uint, isAdmin bool, search, status string) ([]models.Item, error) {
	query := r.db.Model(&models.Item{})

	// User biasa hanya melihat item miliknya sendiri; admin melihat semua item
	if !isAdmin {
		query = query.Where("user_id = ?", userID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if search != "" {
		keyword := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ?", keyword, keyword)
	}

	var items []models.Item
	err := query.Order("id desc").Find(&items).Error
	return items, err
}

func (r *ItemRepository) FindByID(id uint) (*models.Item, error) {
	var item models.Item
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ItemRepository) Update(item *models.Item) error {
	return r.db.Save(item).Error
}

func (r *ItemRepository) Delete(item *models.Item) error {
	return r.db.Delete(item).Error
}
