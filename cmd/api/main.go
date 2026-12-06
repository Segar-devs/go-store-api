// Punto de entrada de la API.
package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/segar/go-store/config"
	"github.com/segar/go-store/internal/db"
	"github.com/segar/go-store/internal/handlers"
	"github.com/segar/go-store/internal/models"
)

func main() {
	// Configurar logging estructurado con slog.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 0) Cargar el archivo .env si existe (no falla si no está).
	if err := godotenv.Load(); err != nil {
		slog.Info("no se encontró archivo .env, usando variables de entorno")
	}

	// 1) Cargar configuración (variables de entorno).
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuración inválida", "error", err)
		os.Exit(1)
	}

	// 2) Conectar a PostgreSQL.
	database, err := db.Connect(cfg.DSN())
	if err != nil {
		slog.Error("no se pudo conectar a la base de datos", "error", err)
		os.Exit(1)
	}

	// 3) Migrar los modelos (crear tablas).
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

	// 4) Sembrar datos por defecto.
	if err := db.SeedCategories(database); err != nil {
		slog.Error("no se pudieron sembrar categorías", "error", err)
		os.Exit(1)
	}

	// 5) Configurar y levantar el router.
	router := (&handlers.Router{DB: database, Secret: cfg.JWTSecret, AllowedOrigins: cfg.AllowedOrigins()}).Setup()

	slog.Info("API escuchando", "port", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		slog.Error("error iniciando el servidor", "error", err)
		os.Exit(1)
	}
}
