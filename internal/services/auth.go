// Package services contiene la lógica de negocio.
package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthService gestiona contraseñas y tokens JWT.
type AuthService struct {
	secret string
}

// NewAuthService crea el servicio de autenticación.
func NewAuthService(secret string) *AuthService {
	return &AuthService{secret: secret}
}

// HashPassword cifra una contraseña con bcrypt.
func (a *AuthService) HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword compara una contraseña con su hash.
func (a *AuthService) CheckPassword(hash, plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	return err == nil
}

// GenerateToken crea un JWT firmado con expiración corta (15 minutos).
func (a *AuthService) GenerateToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(15 * time.Minute).Unix(),
		"type": "access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(a.secret))
}

// TokenPair contiene access y refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64 // segundos
}

// GenerateTokenPair crea un access token corto y un refresh token aleatorio.
func (a *AuthService) GenerateTokenPair(userID uint, role string) (*TokenPair, error) {
	access, err := a.GenerateToken(userID, role)
	if err != nil {
		return nil, err
	}

	refresh, err := generateRandomToken(32)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    15 * 60,
	}, nil
}

// HashRefreshToken devuelve el hash SHA-256 del token.
// Usamos SHA-256 (determinista) para poder buscar el token en BD por su hash.
// Es seguro porque el refresh token es aleatorio de alta entropía (64 bytes hex).
func (a *AuthService) HashRefreshToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ValidateAccessToken valida un JWT de acceso.
func (a *AuthService) ValidateAccessToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(a.secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token inválido")
	}

	// Asegurar que sea un access token.
	if t, _ := claims["type"].(string); t != "access" {
		return nil, errors.New("tipo de token inválido")
	}

	return claims, nil
}

// generateRandomToken genera un token aleatorio seguro en hex.
func generateRandomToken(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

