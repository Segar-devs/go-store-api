package repository

import (
	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// CategoryRepository gestiona las categorías de productos.
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository crea el repositorio de categorías.
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// List devuelve todas las categorías ordenadas por nombre.
func (r *CategoryRepository) List() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Order("name asc").Find(&categories).Error
	return categories, err
}

// FindByID busca una categoría por id.
func (r *CategoryRepository) FindByID(id uint) (*models.Category, error) {
	var c models.Category
	err := r.db.First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Create inserta una nueva categoría.
func (r *CategoryRepository) Create(c *models.Category) error {
	return r.db.Create(c).Error
}

// Update actualiza una categoría.
func (r *CategoryRepository) Update(c *models.Category) error {
	return r.db.Save(c).Error
}

// Delete elimina una categoría por id.
func (r *CategoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}
