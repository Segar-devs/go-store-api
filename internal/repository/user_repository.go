// Package repository implementa el acceso a datos (patrón repositorio).
package repository

import (
	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// UserRepository gestiona el acceso a la tabla users.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository crea el repositorio de usuarios.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserta un nuevo usuario.
func (r *UserRepository) Create(u *models.User) error {
	return r.db.Create(u).Error
}

// FindByEmail busca un usuario por su email (para login).
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByID busca un usuario por su id.
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var u models.User
	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}
