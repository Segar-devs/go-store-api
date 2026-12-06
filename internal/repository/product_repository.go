package repository

import (
	"errors"
	"strings"

	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// ProductRepository gestiona el acceso a la tabla products.
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository crea el repositorio de productos.
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// List devuelve productos activos (no eliminados) con paginación y filtros.
func (r *ProductRepository) List(limit, offset int, search string, categoryID uint) ([]models.Product, error) {
	var products []models.Product
	q := r.db.Preload("Category")

	if search != "" {
		q = q.Where("name ILIKE ?", "%"+search+"%")
	}
	if categoryID > 0 {
		q = q.Where("category_id = ?", categoryID)
	}

	err := q.Limit(limit).Offset(offset).Order("id asc").Find(&products).Error
	return products, err
}

// FindByID busca un producto activo por id.
func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var p models.Product
	err := r.db.Preload("Category").First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// FindByIDUnscoped busca un producto incluyendo eliminados (para pedidos históricos).
func (r *ProductRepository) FindByIDUnscoped(id uint) (*models.Product, error) {
	var p models.Product
	err := r.db.Unscoped().First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Create inserta un nuevo producto.
func (r *ProductRepository) Create(p *models.Product) error {
	return r.db.Create(p).Error
}

// Update actualiza un producto.
func (r *ProductRepository) Update(p *models.Product) error {
	return r.db.Save(p).Error
}

// Delete realiza un soft delete del producto.
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

// IsNotFound indica si un error es "registro no encontrado".
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// IsForeignKeyViolation indica si un error es violación de llave foránea.
func IsForeignKeyViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "23503") ||
		strings.Contains(msg, "foreign key constraint failed") ||
		strings.Contains(msg, "llave foránea") ||
		strings.Contains(msg, "foreign key")
}

// IsUniqueViolation indica si un error es violación de unicidad.
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "23505") ||
		strings.Contains(msg, "unique constraint failed") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "already exists")
}
