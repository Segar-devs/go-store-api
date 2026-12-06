package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
)

// ReviewHandler maneja las reseñas de productos.
type ReviewHandler struct {
	reviews  *repository.ReviewRepository
	products *repository.ProductRepository
}

// NewReviewHandler crea el handler de reseñas.
func NewReviewHandler(reviews *repository.ReviewRepository, products *repository.ProductRepository) *ReviewHandler {
	return &ReviewHandler{reviews: reviews, products: products}
}

// List devuelve las reseñas de un producto con paginación.
func (h *ReviewHandler) List(c *gin.Context) {
	pid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	// Verificar que el producto exista antes de listar sus reseñas.
	if _, err := h.products.FindByID(uint(pid)); err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	reviews, err := h.reviews.ListByProduct(uint(pid), limit, offset)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al listar reseñas")
		return
	}
	jsonOK(c, http.StatusOK, reviews)
}

// Create crea una reseña para un producto (usuario autenticado).
func (h *ReviewHandler) Create(c *gin.Context) {
	pid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	var req struct {
		Rating  int    `json:"rating" binding:"required,min=1,max=5"`
		Comment string `json:"comment" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	// Validar que el producto exista realmente antes de crear la reseña.
	if _, err := h.products.FindByID(uint(pid)); err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	review := &models.Review{
		ProductID: uint(pid),
		UserID:    userID(c),
		Rating:    req.Rating,
		Comment:   req.Comment,
	}
	if err := h.reviews.Create(review); err != nil {
		if err == repository.ErrReviewAlreadyExists {
			jsonError(c, http.StatusConflict, "ya has reseñado este producto")
			return
		}
		jsonError(c, http.StatusInternalServerError, "error al crear reseña")
		return
	}

	jsonOK(c, http.StatusCreated, review)
}
