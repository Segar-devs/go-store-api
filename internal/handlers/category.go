package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
)

// CategoryHandler maneja el CRUD de categorías.
type CategoryHandler struct {
	categories *repository.CategoryRepository
}

// NewCategoryHandler crea el handler de categorías.
func NewCategoryHandler(categories *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

// categoryRequest define los datos permitidos para crear/actualizar una categoría.
type categoryRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Description string `json:"description" binding:"max=255"`
}

// List devuelve todas las categorías (público).
func (h *CategoryHandler) List(c *gin.Context) {
	categories, err := h.categories.List()
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al listar categorías")
		return
	}
	jsonOK(c, http.StatusOK, categories)
}

// Create crea una categoría (admin).
func (h *CategoryHandler) Create(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	cat := &models.Category{Name: req.Name, Description: req.Description}
	if err := h.categories.Create(cat); err != nil {
		handleDBError(c, err)
		return
	}
	jsonOK(c, http.StatusCreated, cat)
}

// Update actualiza una categoría (admin).
func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "categoría no encontrada")
		return
	}

	cat, err := h.categories.FindByID(uint(id))
	if err != nil {
		notFound(c, "categoría no encontrada")
		return
	}

	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	cat.Name = req.Name
	cat.Description = req.Description
	if err := h.categories.Update(cat); err != nil {
		handleDBError(c, err)
		return
	}
	jsonOK(c, http.StatusOK, cat)
}

// Delete elimina una categoría (admin).
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "categoría no encontrada")
		return
	}

	if err := h.categories.Delete(uint(id)); err != nil {
		handleDBError(c, err)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
