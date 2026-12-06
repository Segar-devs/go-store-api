package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/db"
	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const testSecret = "test-secret-jwt-key-de-32-bytes!!"

// setupTestRouter crea un router con BD SQLite temporal para tests.
func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	path := filepath.Join(t.TempDir(), "test.db?_fk=1")
	database, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)

	// Forzar activación de foreign keys en SQLite (aunque _fk=1 debería bastar).
	database.Exec("PRAGMA foreign_keys = ON;")

	db.AutoMigrate(
		database,
		&models.User{},
		&models.RefreshToken{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Review{},
	)

	t.Cleanup(func() {
		if sqlDB, err := database.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	router := (&Router{DB: database, Secret: testSecret, AllowedOrigins: []string{"*"}}).Setup()
	return router, database
}

// hashPassword genera un hash bcrypt para tests.
func hashPassword(t *testing.T, plain string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	require.NoError(t, err)
	return string(h)
}

// createUser inserta un usuario directamente en BD con contraseña hasheada.
func createUser(t *testing.T, database *gorm.DB, name, email, role, password string) *models.User {
	t.Helper()
	u := &models.User{
		Name:     name,
		Email:    email,
		Password: hashPassword(t, password),
		Role:     role,
	}
	require.NoError(t, database.Create(u).Error)
	return u
}

// loginAndGetToken hace login y devuelve el access token.
func loginAndGetToken(t *testing.T, router *gin.Engine, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, "login falló: %s", w.Body.String())
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp["access_token"].(string)
}

func TestHealth(t *testing.T) {
	router, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestRegisterAndLogin(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Registro.
	body, _ := json.Marshal(map[string]string{
		"name":     "Juan",
		"email":    "juan@test.com",
		"password": "clave1234",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Login.
	token := loginAndGetToken(t, router, "juan@test.com", "clave1234")
	assert.NotEmpty(t, token)
}

func TestCreateCategoryRequiresAdmin(t *testing.T) {
	router, database := setupTestRouter(t)

	createUser(t, database, "Cliente", "cliente@test.com", "cliente", "cliente123")
	clientToken := loginAndGetToken(t, router, "cliente@test.com", "cliente123")

	body, _ := json.Marshal(map[string]string{"name": "Hogar"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	createUser(t, database, "Admin", "admin@test.com", "admin", "admin123")
	adminToken := loginAndGetToken(t, router, "admin@test.com", "admin123")

	req = httptest.NewRequest(http.MethodPost, "/api/v1/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateProductWithInvalidCategory(t *testing.T) {
	router, database := setupTestRouter(t)
	createUser(t, database, "Admin", "admin@test.com", "admin", "admin123")
	token := loginAndGetToken(t, router, "admin@test.com", "admin123")

	body, _ := json.Marshal(map[string]interface{}{
		"name":        "Producto",
		"price":       10,
		"stock":       5,
		"category_id": 999,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "categoría")
}

func TestSoftDeleteProduct(t *testing.T) {
	router, database := setupTestRouter(t)
	createUser(t, database, "Admin", "admin@test.com", "admin", "admin123")
	token := loginAndGetToken(t, router, "admin@test.com", "admin123")

	// Crear categoría y producto.
	database.Create(&models.Category{Name: "Cat"})
	database.Create(&models.Product{Name: "Mouse", Price: 20, Stock: 10, CategoryID: ptr(uint(1))})

	// Eliminar (soft delete).
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)

	// Listar productos: no debe aparecer.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "Mouse")
}

func TestDuplicateReviewRejected(t *testing.T) {
	router, database := setupTestRouter(t)
	createUser(t, database, "Admin", "admin@test.com", "admin", "admin123")
	createUser(t, database, "Client", "client@test.com", "cliente", "client123")

	adminToken := loginAndGetToken(t, router, "admin@test.com", "admin123")
	clientToken := loginAndGetToken(t, router, "client@test.com", "client123")

	// Crear categoría y producto como admin.
	database.Create(&models.Category{Name: "Cat"})
	database.Create(&models.Product{Name: "Keyboard", Price: 50, Stock: 10, CategoryID: ptr(uint(1))})
	_ = adminToken

	// Primera reseña: OK.
	body, _ := json.Marshal(map[string]interface{}{"rating": 5, "comment": "Great"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products/1/reviews", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Segunda reseña del mismo usuario al mismo producto: conflicto.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/products/1/reviews", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestReviewNonExistentProduct(t *testing.T) {
	router, database := setupTestRouter(t)
	createUser(t, database, "Client", "client@test.com", "cliente", "client123")
	clientToken := loginAndGetToken(t, router, "client@test.com", "client123")

	body, _ := json.Marshal(map[string]interface{}{"rating": 5})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products/999/reviews", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+clientToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestRefreshTokenFlow(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Registro y login.
	body, _ := json.Marshal(map[string]string{
		"name":     "Juan",
		"email":    "juan@test.com",
		"password": "clave1234",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	loginBody, _ := json.Marshal(map[string]string{"email": "juan@test.com", "password": "clave1234"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var loginResp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &loginResp))
	refreshToken := loginResp["refresh_token"].(string)
	assert.NotEmpty(t, refreshToken)

	// Refresh.
	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": refreshToken})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var refreshResp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &refreshResp))
	assert.NotEmpty(t, refreshResp["access_token"])
}

func TestAccessTokenExpiration(t *testing.T) {
	svc := services.NewAuthService(testSecret)
	token, err := svc.GenerateToken(1, "cliente")
	require.NoError(t, err)

	claims, err := svc.ValidateAccessToken(token)
	require.NoError(t, err)
	assert.Equal(t, "access", claims["type"])

	// Verificar expiración en ~15 minutos.
	exp, ok := claims["exp"].(float64)
	require.True(t, ok)
	assert.InDelta(t, time.Now().Add(15*time.Minute).Unix(), int64(exp), 5)
}

func ptr[T any](v T) *T {
	return &v
}
