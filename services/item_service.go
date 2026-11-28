package services

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"oprec-backend-oti/models"
	"oprec-backend-oti/repositories"
	"oprec-backend-oti/response"
)

type ItemService struct {
	itemRepo *repositories.ItemRepository
}

func NewItemService(itemRepo *repositories.ItemRepository) *ItemService {
	return &ItemService{itemRepo: itemRepo}
}

func (s *ItemService) Create(userID uint, input models.CreateItemInput) (*models.Item, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, response.BadRequest("title tidak boleh kosong")
	}

	status := input.Status
	if status == "" {
		status = "pending"
	}

	item := &models.Item{
		UserID:      userID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      status,
	}

	if err := s.itemRepo.Create(item); err != nil {
		return nil, response.Internal(err)
	}
	return item, nil
}

func (s *ItemService) GetAll(userID uint, role, search, status string) ([]models.Item, error) {
	if status != "" && status != "pending" && status != "on_progress" && status != "done" {
		return nil, response.BadRequest("filter status harus pending, on_progress, atau done")
	}

	isAdmin := role == "admin"
	items, err := s.itemRepo.FindAll(userID, isAdmin, search, status)
	if err != nil {
		return nil, response.Internal(err)
	}
	return items, nil
}

func (s *ItemService) GetByID(itemID, userID uint, role string) (*models.Item, error) {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("item tidak ditemukan")
		}
		return nil, response.Internal(err)
	}

	if item.UserID != userID && role != "admin" {
		return nil, response.Forbidden("tidak punya akses ke item milik user lain")
	}
	return item, nil
}

func (s *ItemService) Update(itemID, userID uint, role string, input models.UpdateItemInput) (*models.Item, error) {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("item tidak ditemukan")
		}
		return nil, response.Internal(err)
	}

	if item.UserID != userID && role != "admin" {
		return nil, response.Forbidden("tidak punya akses ke item milik user lain")
	}

	if strings.TrimSpace(input.Title) == "" && strings.TrimSpace(input.Description) == "" && input.Status == "" {
		return nil, response.BadRequest("minimal satu field harus diisi untuk update")
	}

	if trimmedTitle := strings.TrimSpace(input.Title); trimmedTitle != "" {
		item.Title = trimmedTitle
	}
	if input.Description != "" {
		item.Description = strings.TrimSpace(input.Description)
	}
	if input.Status != "" {
		item.Status = input.Status
	}

	if err := s.itemRepo.Update(item); err != nil {
		return nil, response.Internal(err)
	}
	return item, nil
}

func (s *ItemService) Delete(itemID, userID uint, role string) error {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.NotFound("item tidak ditemukan")
		}
		return response.Internal(err)
	}

	if item.UserID != userID && role != "admin" {
		return response.Forbidden("tidak punya akses ke item milik user lain")
	}

	if err := s.itemRepo.Delete(item); err != nil {
		return response.Internal(err)
	}
	return nil
}
