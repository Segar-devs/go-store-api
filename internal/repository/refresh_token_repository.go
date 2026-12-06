package repository

import (
	"time"

	"github.com/segar/go-store/internal/models"
	"gorm.io/gorm"
)

// RefreshTokenRepository gestiona los tokens de refresco.
type RefreshTokenRepository struct {
	db *gorm.DB
}

// NewRefreshTokenRepository crea el repositorio.
func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Create guarda un nuevo refresh token.
func (r *RefreshTokenRepository) Create(rt *models.RefreshToken) error {
	return r.db.Create(rt).Error
}

// FindValid busca un token de refresco válido (no revocado, no expirado).
func (r *RefreshTokenRepository) FindValid(tokenHash string) (*models.RefreshToken, error) {
	var rt models.RefreshToken
	err := r.db.
		Where("token_hash = ? AND revoked = ? AND expires_at > ?", tokenHash, false, time.Now()).
		First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

// Revoke marca un token como revocado.
func (r *RefreshTokenRepository) Revoke(tokenHash string) error {
	return r.db.Model(&models.RefreshToken{}).
		Where("token_hash = ?", tokenHash).
		Update("revoked", true).Error
}

// RevokeAllByUser revoca todos los tokens de un usuario (logout global).
func (r *RefreshTokenRepository) RevokeAllByUser(userID uint) error {
	return r.db.Model(&models.RefreshToken{}).
		Where("user_id = ?", userID).
		Update("revoked", true).Error
}
