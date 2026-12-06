package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
)

// ProductHandler maneja el CRUD de productos.
type ProductHandler struct {
	products *repository.ProductRepository
}

// NewProductHandler crea el handler de productos.
func NewProductHandler(products *repository.ProductRepository) *ProductHandler {
	return &ProductHandler{products: products}
}

// request de creación/actualización de producto.
type productRequest struct {
	Name        string  `json:"name" binding:"required,min=2,max=200"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	ImageURL    string  `json:"image_url"`
	CategoryID  *uint   `json:"category_id"`
}

// List devuelve productos activos con paginación y filtros.
func (h *ProductHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	search := c.Query("search")

	var catID uint
	if v := c.Query("category_id"); v != "" {
		n, _ := strconv.Atoi(v)
		catID = uint(n)
	}

	// Limitar valores absurdos.
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	products, err := h.products.List(limit, offset, search, catID)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al listar productos")
		return
	}

	jsonOK(c, http.StatusOK, products)
}

// Get devuelve un producto por id.
func (h *ProductHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	p, err := h.products.FindByID(uint(id))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	jsonOK(c, http.StatusOK, p)
}

// Create crea un producto (requiere admin).
func (h *ProductHandler) Create(c *gin.Context) {
	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	p := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		ImageURL:    req.ImageURL,
		CategoryID:  req.CategoryID,
	}
	if err := h.products.Create(p); err != nil {
		handleDBError(c, err)
		return
	}

	jsonOK(c, http.StatusCreated, p)
}

// Update actualiza un producto (requiere admin).
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	p, err := h.products.FindByID(uint(id))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	p.Name = req.Name
	p.Description = req.Description
	p.Price = req.Price
	p.Stock = req.Stock
	p.ImageURL = req.ImageURL
	p.CategoryID = req.CategoryID

	if err := h.products.Update(p); err != nil {
		handleDBError(c, err)
		return
	}

	jsonOK(c, http.StatusOK, p)
}

// Delete realiza un soft delete de un producto (requiere admin).
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	if _, err := h.products.FindByID(uint(id)); err != nil {
		notFound(c, "producto no encontrado")
		return
	}

	if err := h.products.Delete(uint(id)); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al eliminar producto")
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// handleDBError convierte errores comunes de BD en respuestas HTTP claras.
func handleDBError(c *gin.Context, err error) {
	if repository.IsForeignKeyViolation(err) {
		jsonError(c, http.StatusBadRequest, "la categoría seleccionada no existe")
		return
	}
	if repository.IsUniqueViolation(err) {
		jsonError(c, http.StatusConflict, "ya existe un registro con esos datos")
		return
	}
	jsonError(c, http.StatusInternalServerError, "error en la base de datos")
}
