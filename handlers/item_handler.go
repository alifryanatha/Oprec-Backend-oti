package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"oprec-backend-oti/models"
	"oprec-backend-oti/services"
)

type ItemHandler struct {
	itemService *services.ItemService
}

func NewItemHandler(itemService *services.ItemService) *ItemHandler {
	return &ItemHandler{itemService: itemService}
}

func (h *ItemHandler) Create(c *gin.Context) {
	var input models.CreateItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	item, err := h.itemService.Create(userID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat item"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "item berhasil dibuat",
		"data":    item,
	})
}

func (h *ItemHandler) GetAll(c *gin.Context) {
	userID := c.GetUint("user_id")
	role := c.GetString("role")
	search := c.Query("search")
	status := c.Query("status")

	items, err := h.itemService.GetAll(userID, role, search, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data item"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "berhasil mengambil daftar item",
		"data":    items,
	})
}

func (h *ItemHandler) GetByID(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id harus berupa angka positif"})
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	item, err := h.itemService.GetByID(itemID, userID, role)
	if err != nil {
		handleItemError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "berhasil mengambil detail item",
		"data":    item,
	})
}

func (h *ItemHandler) Update(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id harus berupa angka positif"})
		return
	}

	var input models.UpdateItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	item, err := h.itemService.Update(itemID, userID, role, input)
	if err != nil {
		handleItemError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "item berhasil diupdate",
		"data":    item,
	})
}

func (h *ItemHandler) Delete(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id harus berupa angka positif"})
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	if err := h.itemService.Delete(itemID, userID, role); err != nil {
		handleItemError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "item berhasil dihapus",
	})
}

func parseUintParam(raw string) (uint, error) {
	val, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || val == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(val), nil
}

func handleItemError(c *gin.Context, err error) {
	if errors.Is(err, services.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, services.ErrForbidden) {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan pada server"})
}
