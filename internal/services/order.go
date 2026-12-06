// Lógica de negocio para el checkout (carrito → pedido).
package services

import (
	"errors"

	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
	"gorm.io/gorm"
)

// OrderService orquesta la creación de pedidos desde el carrito.
type OrderService struct {
	db       *gorm.DB
	orders   *repository.OrderRepository
	carts    *repository.CartRepository
	products *repository.ProductRepository
}

// NewOrderService crea el servicio de pedidos.
func NewOrderService(
	db *gorm.DB,
	orders *repository.OrderRepository,
	carts *repository.CartRepository,
	products *repository.ProductRepository,
) *OrderService {
	return &OrderService{db: db, orders: orders, carts: carts, products: products}
}

// ErrEmptyCart indica que el carrito está vacío.
var ErrEmptyCart = errors.New("el carrito está vacío")

// ErrInsufficientStock indica que no hay stock suficiente.
var ErrInsufficientStock = errors.New("stock insuficiente")

// ShippingInfo son los datos de entrega de un pedido.
type ShippingInfo struct {
	Name    string
	Phone   string
	Address string
	City    string
}

// Checkout convierte el carrito del usuario en un pedido (sin datos de envío).
func (s *OrderService) Checkout(userID uint) (*models.Order, error) {
	return s.checkout(userID, nil)
}

// CheckoutWithShipping convierte el carrito en un pedido con datos de envío.
func (s *OrderService) CheckoutWithShipping(userID uint, shipping *ShippingInfo) (*models.Order, error) {
	return s.checkout(userID, shipping)
}

// checkout contiene la lógica transaccional del checkout.
// Toda la lógica corre dentro de UNA transacción (tx) para que las operaciones
// sean atómicas: si algo falla a la mitad, no queda un estado inconsistente.
//
// Pasos:
//   1. Obtener el carrito con sus items.
//   2. Validar stock de cada producto.
//   3. Calcular el total.
//   4. Crear el pedido y sus items.
//   5. Descontar stock.
//   6. Vaciar el carrito.
func (s *OrderService) checkout(userID uint, shipping *ShippingInfo) (*models.Order, error) {
	var order models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 1) Obtener el carrito con items usando LA TRANSACCIÓN (tx).
		var cart models.Cart
		if err := tx.
			Preload("Items.Product").
			Where("user_id = ?", userID).
			First(&cart).Error; err != nil {
			return err
		}
		if len(cart.Items) == 0 {
			return ErrEmptyCart
		}

		// 2) Validar stock y calcular total.
		order = models.Order{UserID: userID, Status: "pendiente"}
		if shipping != nil {
			order.ShippingName = shipping.Name
			order.ShippingPhone = shipping.Phone
			order.ShippingAddress = shipping.Address
			order.ShippingCity = shipping.City
		}
		var total float64

		for _, item := range cart.Items {
			var p models.Product
			if err := tx.First(&p, item.ProductID).Error; err != nil {
				return err
			}
			if p.Stock < item.Quantity {
				return ErrInsufficientStock
			}

			order.Items = append(order.Items, models.OrderItem{
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				UnitPrice: p.Price,
			})
			total += p.Price * float64(item.Quantity)
		}
		order.Total = total

		// 3) Crear el pedido con sus items.
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		// 4) Descontar stock.
		for _, oi := range order.Items {
			if err := tx.Model(&models.Product{}).
				Where("id = ?", oi.ProductID).
				UpdateColumn("stock", gorm.Expr("stock - ?", oi.Quantity)).Error; err != nil {
				return err
			}
		}

		// 5) Vaciar el carrito.
		if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &order, nil
}
