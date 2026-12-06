package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
	"gorm.io/gorm"
)

// CartHandler maneja el carrito de compras.
type CartHandler struct {
	carts *repository.CartRepository
}

// NewCartHandler crea el handler de carritos.
func NewCartHandler(carts *repository.CartRepository) *CartHandler {
	return &CartHandler{carts: carts}
}

// userID extrae el id del usuario autenticado del contexto.
func userID(c *gin.Context) uint {
	if v, ok := c.Get("user_id"); ok {
		// el claim sub viene como float64 en el JWT.
		if f, ok := v.(float64); ok {
			return uint(f)
		}
	}
	return 0
}

// Get devuelve el carrito del usuario (lo crea si no existe).
func (h *CartHandler) Get(c *gin.Context) {
	uid := userID(c)

	cart, err := h.carts.GetByUser(uid)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Crear carrito vacío.
		cart = &models.Cart{UserID: uid}
		if err := h.carts.Create(cart); err != nil {
			jsonError(c, http.StatusInternalServerError, "error al crear carrito")
			return
		}
		cart, _ = h.carts.GetByUser(uid)
	} else if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al obtener carrito")
		return
	}

	jsonOK(c, http.StatusOK, cart)
}

// request para agregar item al carrito.
type addItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// AddItem agrega un producto al carrito.
func (h *CartHandler) AddItem(c *gin.Context) {
	var req addItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	uid := userID(c)
	cart, err := h.carts.GetByUser(uid)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cart = &models.Cart{UserID: uid}
		if err := h.carts.Create(cart); err != nil {
			jsonError(c, http.StatusInternalServerError, "error al crear carrito")
			return
		}
	} else if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al obtener carrito")
		return
	}

	if err := h.carts.AddItem(cart.ID, req.ProductID, req.Quantity); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al agregar al carrito")
		return
	}

	cart, _ = h.carts.GetByUser(uid)
	jsonOK(c, http.StatusOK, cart)
}

// UpdateItem cambia la cantidad de un item.
func (h *CartHandler) UpdateItem(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "item no encontrado")
		return
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "cantidad inválida")
		return
	}

	if err := h.carts.UpdateQuantity(uint(id), req.Quantity); err != nil {
		notFound(c, "item no encontrado")
		return
	}

	jsonOK(c, http.StatusOK, gin.H{"updated": true})
}

// RemoveItem elimina un item del carrito.
func (h *CartHandler) RemoveItem(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "item no encontrado")
		return
	}

	if err := h.carts.RemoveItem(uint(id)); err != nil {
		notFound(c, "item no encontrado")
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
