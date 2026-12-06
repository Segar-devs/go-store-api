package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/repository"
	"github.com/segar/go-store/internal/services"
)

// OrderHandler maneja pedidos.
type OrderHandler struct {
	orders  *repository.OrderRepository
	 service *services.OrderService
}

// NewOrderHandler crea el handler de pedidos.
func NewOrderHandler(orders *repository.OrderRepository, svc *services.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders, service: svc}
}

// checkoutRequest son los datos de envío opcionales del checkout.
type checkoutRequest struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	City    string `json:"city"`
}

// Checkout convierte el carrito del usuario en un pedido.
func (h *OrderHandler) Checkout(c *gin.Context) {
	var req checkoutRequest
	_ = c.ShouldBindJSON(&req) // el cuerpo es opcional

	var shipping *services.ShippingInfo
	if req.Name != "" || req.Address != "" || req.Phone != "" || req.City != "" {
		shipping = &services.ShippingInfo{
			Name:    req.Name,
			Phone:   req.Phone,
			Address: req.Address,
			City:    req.City,
		}
	}

	order, err := h.service.CheckoutWithShipping(userID(c), shipping)
	if err != nil {
		switch err {
		case services.ErrEmptyCart:
			jsonError(c, http.StatusBadRequest, "el carrito está vacío")
		case services.ErrInsufficientStock:
			jsonError(c, http.StatusBadRequest, "no hay stock suficiente para completar el pedido")
		default:
			jsonError(c, http.StatusInternalServerError, "error al procesar el pedido")
		}
		return
	}

	jsonOK(c, http.StatusCreated, order)
}

// List devuelve los pedidos del usuario autenticado con paginación.
func (h *OrderHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	orders, err := h.orders.ListByUser(userID(c), limit, offset)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al listar pedidos")
		return
	}

	jsonOK(c, http.StatusOK, orders)
}

// Get devuelve el detalle de un pedido del usuario.
func (h *OrderHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "pedido no encontrado")
		return
	}

	o, err := h.orders.FindByID(uint(id), userID(c))
	if err != nil {
		notFound(c, "pedido no encontrado")
		return
	}

	jsonOK(c, http.StatusOK, o)
}

// UpdateStatus cambia el estado de un pedido (admin).
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		notFound(c, "pedido no encontrado")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	// Verificar que el pedido exista (sin restricción de usuario, es admin).
	if _, err := h.orders.FindByIDAdmin(uint(id)); err != nil {
		notFound(c, "pedido no encontrado")
		return
	}

	if err := h.orders.UpdateStatus(uint(id), req.Status); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al actualizar el pedido")
		return
	}

	jsonOK(c, http.StatusOK, gin.H{"message": "estado actualizado"})
}
