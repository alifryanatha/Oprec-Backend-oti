package services

import (
	"errors"

	"oprec-backend-oti/models"
	"oprec-backend-oti/repositories"
)

var (
	ErrNotFound  = errors.New("item tidak ditemukan")
	ErrForbidden = errors.New("tidak punya akses ke item milik user lain")
)

type ItemService struct {
	itemRepo *repositories.ItemRepository
}

func NewItemService(itemRepo *repositories.ItemRepository) *ItemService {
	return &ItemService{itemRepo: itemRepo}
}

func (s *ItemService) Create(userID uint, input models.CreateItemInput) (*models.Item, error) {
	status := input.Status
	if status == "" {
		status = "pending"
	}

	item := &models.Item{
		UserID:      userID,
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
	}

	if err := s.itemRepo.Create(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ItemService) GetAll(userID uint, role, search, status string) ([]models.Item, error) {
	isAdmin := role == "admin"
	return s.itemRepo.FindAll(userID, isAdmin, search, status)
}

func (s *ItemService) GetByID(itemID, userID uint, role string) (*models.Item, error) {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		return nil, ErrNotFound
	}

	// Authorization: hanya pemilik item atau admin yang boleh melihat
	if item.UserID != userID && role != "admin" {
		return nil, ErrForbidden
	}
	return item, nil
}

func (s *ItemService) Update(itemID, userID uint, role string, input models.UpdateItemInput) (*models.Item, error) {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		return nil, ErrNotFound
	}

	// Authorization: hanya pemilik item atau admin yang boleh mengubah
	if item.UserID != userID && role != "admin" {
		return nil, ErrForbidden
	}

	if input.Title != "" {
		item.Title = input.Title
	}
	if input.Description != "" {
		item.Description = input.Description
	}
	if input.Status != "" {
		item.Status = input.Status
	}

	if err := s.itemRepo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ItemService) Delete(itemID, userID uint, role string) error {
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil {
		return ErrNotFound
	}

	// Authorization: hanya pemilik item atau admin yang boleh menghapus
	if item.UserID != userID && role != "admin" {
		return ErrForbidden
	}

	return s.itemRepo.Delete(item)
}
