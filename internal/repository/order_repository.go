package repository

import (
	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// OrderRepository gestiona los pedidos.
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository crea el repositorio de pedidos.
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// ListByUser devuelve los pedidos de un usuario con paginación.
// Usa Unscoped en los items para conservar el producto aunque haya sido eliminado.
func (r *OrderRepository) ListByUser(userID uint, limit, offset int) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.
		Where("user_id = ?", userID).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("Items.Product", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Limit(limit).Offset(offset).
		Order("created_at desc").
		Find(&orders).Error
	return orders, err
}

// FindByID busca un pedido por id, asegurando que pertenezca al usuario.
func (r *OrderRepository) FindByID(id, userID uint) (*models.Order, error) {
	var o models.Order
	err := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("Items.Product", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// FindByIDAdmin busca un pedido por id sin restricción de usuario (admin).
func (r *OrderRepository) FindByIDAdmin(id uint) (*models.Order, error) {
	var o models.Order
	err := r.db.
		Where("id = ?", id).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		Preload("Items.Product", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// UpdateStatus cambia el estado de un pedido.
func (r *OrderRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}
