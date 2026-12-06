// Package handlers también contiene el router de la API.
package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/segar/go-store/internal/middleware"
	"github.com/segar/go-store/internal/repository"
	"github.com/segar/go-store/internal/services"
	"gorm.io/gorm"
)

// Router configura todas las rutas de la API.
type Router struct {
	DB               *gorm.DB
	Secret           string
	AllowedOrigins   []string
}

// Setup crea el router con sus rutas y middlewares.
func (r *Router) Setup() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// ===================== MIDDLEWARES DE SEGURIDAD =====================
	// 1) Rate limit general: 50 req/seg con ráfaga de 100.
	globalLimiter := middleware.NewRateLimiter(50, 100)

	// 2) Rate limit más estricto para login/registro (anti fuerza bruta):
	//    3 req/seg con ráfaga de 5.
	authLimiter := middleware.NewRateLimiter(3, 5)

	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORS(r.AllowedOrigins))
	router.Use(middleware.BodyLimit(1 << 20)) // 1 MB máximo por petición
	router.Use(globalLimiter.Limit())

	// Repositorios.
	userRepo := repository.NewUserRepository(r.DB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(r.DB)
	categoryRepo := repository.NewCategoryRepository(r.DB)
	productRepo := repository.NewProductRepository(r.DB)
	cartRepo := repository.NewCartRepository(r.DB)
	orderRepo := repository.NewOrderRepository(r.DB)
	reviewRepo := repository.NewReviewRepository(r.DB)

	// Servicios.
	authSvc := services.NewAuthService(r.Secret)
	orderSvc := services.NewOrderService(r.DB, orderRepo, cartRepo, productRepo)

	// Handlers.
	authHandler := NewAuthHandler(userRepo, refreshTokenRepo, authSvc)
	categoryHandler := NewCategoryHandler(categoryRepo)
	productHandler := NewProductHandler(productRepo)
	cartHandler := NewCartHandler(cartRepo)
	orderHandler := NewOrderHandler(orderRepo, orderSvc)
	reviewHandler := NewReviewHandler(reviewRepo, productRepo)

	// Ruta de salud (sin rate limit estricto).
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Documentación interactiva (Swagger UI + OpenAPI).
	r.setupDocs(router)

	// Grupo público.
	v1 := router.Group("/api/v1")
	{
		// Auth con rate limit estricto (anti fuerza bruta).
		authGroup := v1.Group("")
		authGroup.Use(authLimiter.Limit())
		{
			authGroup.POST("/auth/register", authHandler.Register)
			authGroup.POST("/auth/login", authHandler.Login)
		}
		// Refresh y logout también son auth pero no necesitan rate limit tan estricto.
		v1.POST("/auth/refresh", authHandler.Refresh)
		v1.POST("/auth/logout", authHandler.Logout)

		// Categorías: lectura pública.
		v1.GET("/categories", categoryHandler.List)

		// Productos: lectura pública.
		v1.GET("/products", productHandler.List)
		v1.GET("/products/:id", productHandler.Get)

		// Reseñas: lectura pública de un producto.
		v1.GET("/products/:id/reviews", reviewHandler.List)
	}

	// Grupo protegido por JWT.
	protected := v1.Group("")
	protected.Use(middleware.JWTAuth(r.Secret))
	{
		// Carrito (usuario autenticado).
		protected.GET("/cart", cartHandler.Get)
		protected.POST("/cart/items", cartHandler.AddItem)
		protected.PUT("/cart/items/:id", cartHandler.UpdateItem)
		protected.DELETE("/cart/items/:id", cartHandler.RemoveItem)

		// Pedidos (usuario autenticado).
		protected.POST("/orders/checkout", orderHandler.Checkout)
		protected.GET("/orders", orderHandler.List)
		protected.GET("/orders/:id", orderHandler.Get)

		// Reseñas: crear (usuario autenticado).
		protected.POST("/products/:id/reviews", reviewHandler.Create)

		// Admin.
		admin := protected.Group("")
		admin.Use(middleware.RequireRole("admin"))
		{
			admin.POST("/categories", categoryHandler.Create)
			admin.PUT("/categories/:id", categoryHandler.Update)
			admin.DELETE("/categories/:id", categoryHandler.Delete)

			admin.POST("/products", productHandler.Create)
			admin.PUT("/products/:id", productHandler.Update)
			admin.DELETE("/products/:id", productHandler.Delete)
			admin.PATCH("/orders/:id/status", orderHandler.UpdateStatus)
		}
	}

	return router
}
