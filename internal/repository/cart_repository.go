package repository

import (
	"errors"

	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// ErrNotFound indica que el recurso no existe.
var ErrNotFound = errors.New("recurso no encontrado")

// CartRepository gestiona el carrito de compras.
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository crea el repositorio de carritos.
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// GetByUser devuelve el carrito de un usuario con sus items y productos.
func (r *CartRepository) GetByUser(userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Preload("Items.Product").
		Where("user_id = ?", userID).
		First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

// Create crea un carrito vacío para un usuario.
func (r *CartRepository) Create(cart *models.Cart) error {
	return r.db.Create(cart).Error
}

// AddItem agrega un producto al carrito (o suma cantidad si ya existe).
func (r *CartRepository) AddItem(cartID, productID uint, quantity int) error {
	var item models.CartItem
	err := r.db.
		Where("cart_id = ? AND product_id = ?", cartID, productID).
		First(&item).Error

	if err == nil {
		// Ya existe: sumamos la cantidad.
		item.Quantity += quantity
		return r.db.Save(&item).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// No existe: lo creamos.
	item = models.CartItem{CartID: cartID, ProductID: productID, Quantity: quantity}
	return r.db.Create(&item).Error
}

// UpdateQuantity cambia la cantidad de un item.
func (r *CartRepository) UpdateQuantity(itemID uint, quantity int) error {
	res := r.db.Model(&models.CartItem{}).
		Where("id = ?", itemID).
		Update("quantity", quantity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// RemoveItem elimina un item del carrito.
func (r *CartRepository) RemoveItem(itemID uint) error {
	res := r.db.Delete(&models.CartItem{}, itemID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Clear elimina todos los items de un carrito.
func (r *CartRepository) Clear(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}
