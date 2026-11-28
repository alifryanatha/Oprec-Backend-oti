package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"oprec-backend-oti/models"
	"oprec-backend-oti/response"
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
		response.ValidationError(c, err)
		return
	}

	userID := c.GetUint("user_id")
	item, err := h.itemService.Create(userID, input)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "item berhasil dibuat", item)
}

func (h *ItemHandler) GetAll(c *gin.Context) {
	userID := c.GetUint("user_id")
	role := c.GetString("role")
	search := c.Query("search")
	status := c.Query("status")

	items, err := h.itemService.GetAll(userID, role, search, status)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "berhasil mengambil daftar item", items)
}

func (h *ItemHandler) GetByID(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	item, err := h.itemService.GetByID(itemID, userID, role)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "berhasil mengambil detail item", item)
}

func (h *ItemHandler) Update(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var input models.UpdateItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.ValidationError(c, err)
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	item, err := h.itemService.Update(itemID, userID, role, input)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "item berhasil diupdate", item)
}

func (h *ItemHandler) Delete(c *gin.Context) {
	itemID, err := parseUintParam(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	userID := c.GetUint("user_id")
	role := c.GetString("role")

	if err := h.itemService.Delete(itemID, userID, role); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "item berhasil dihapus", nil)
}

func parseUintParam(raw string) (uint, error) {
	val, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || val == 0 {
		return 0, response.BadRequest("id harus berupa angka positif")
	}
	return uint(val), nil
}
