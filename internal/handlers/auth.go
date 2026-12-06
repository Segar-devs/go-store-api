package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
	"github.com/segar/go-store/internal/services"
)

// AuthHandler maneja registro, login, refresh y logout.
type AuthHandler struct {
	users         *repository.UserRepository
	refreshTokens *repository.RefreshTokenRepository
	auth          *services.AuthService
}

// NewAuthHandler crea el handler de autenticación.
func NewAuthHandler(users *repository.UserRepository, refreshTokens *repository.RefreshTokenRepository, auth *services.AuthService) *AuthHandler {
	return &AuthHandler{users: users, refreshTokens: refreshTokens, auth: auth}
}

// request de registro.
type registerRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// request de login.
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register crea un usuario nuevo (contraseña con bcrypt).
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos: "+err.Error())
		return
	}

	// Verificar que el email no exista.
	if _, err := h.users.FindByEmail(req.Email); err == nil {
		jsonError(c, http.StatusConflict, "el email ya está registrado")
		return
	}

	hash, err := h.auth.HashPassword(req.Password)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al procesar la contraseña")
		return
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hash,
		Role:     "cliente",
	}
	if err := h.users.Create(user); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al crear el usuario")
		return
	}

	jsonOK(c, http.StatusCreated, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}

// Login valida credenciales y devuelve access + refresh tokens.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "datos inválidos")
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil || !h.auth.CheckPassword(user.Password, req.Password) {
		jsonError(c, http.StatusUnauthorized, "credenciales inválidas")
		return
	}

	pair, err := h.auth.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al generar tokens")
		return
	}

	// Guardar el hash del refresh token en BD.
	rt := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: h.auth.HashRefreshToken(pair.RefreshToken),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	if err := h.refreshTokens.Create(rt); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al guardar sesión")
		return
	}

	jsonOK(c, http.StatusOK, gin.H{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// Refresh renueva el access token usando un refresh token válido.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "refresh token requerido")
		return
	}

	hash := h.auth.HashRefreshToken(req.RefreshToken)
	rt, err := h.refreshTokens.FindValid(hash)
	if err != nil {
		jsonError(c, http.StatusUnauthorized, "refresh token inválido o expirado")
		return
	}

	user, err := h.users.FindByID(rt.UserID)
	if err != nil {
		jsonError(c, http.StatusUnauthorized, "usuario no encontrado")
		return
	}

	access, err := h.auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "error al generar token")
		return
	}

	jsonOK(c, http.StatusOK, gin.H{
		"access_token": access,
		"expires_in":   15 * 60,
	})
}

// Logout revoca el refresh token actual.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "refresh token requerido")
		return
	}

	hash := h.auth.HashRefreshToken(req.RefreshToken)
	if err := h.refreshTokens.Revoke(hash); err != nil {
		jsonError(c, http.StatusInternalServerError, "error al cerrar sesión")
		return
	}

	jsonOK(c, http.StatusOK, gin.H{"message": "sesión cerrada"})
}
