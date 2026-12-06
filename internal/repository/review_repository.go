package repository

import (
	"errors"

	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// ErrReviewAlreadyExists indica que el usuario ya reseñó el producto.
var ErrReviewAlreadyExists = errors.New("ya has reseñado este producto")

// ReviewRepository gestiona las reseñas de productos.
type ReviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository crea el repositorio de reseñas.
func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// ListByProduct devuelve las reseñas de un producto con paginación.
func (r *ReviewRepository) ListByProduct(productID uint, limit, offset int) ([]models.Review, error) {
	var reviews []models.Review
	err := r.db.
		Where("product_id = ?", productID).
		Limit(limit).Offset(offset).
		Order("created_at desc").
		Find(&reviews).Error
	return reviews, err
}

// HasReviewed indica si un usuario ya reseñó un producto.
func (r *ReviewRepository) HasReviewed(userID, productID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Review{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Count(&count).Error
	return count > 0, err
}

// Create crea una reseña validando que no exista una previa.
func (r *ReviewRepository) Create(review *models.Review) error {
	exists, err := r.HasReviewed(review.UserID, review.ProductID)
	if err != nil {
		return err
	}
	if exists {
		return ErrReviewAlreadyExists
	}
	return r.db.Create(review).Error
}
