// Package db gestiona la conexión a PostgreSQL y las migraciones.
package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/segar/go-store/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect abre la conexión a PostgreSQL usando GORM.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

// AutoMigrate crea o actualiza las tablas de los modelos indicados.
func AutoMigrate(db *gorm.DB, models ...interface{}) {
	if err := db.AutoMigrate(models...); err != nil {
		slog.ErrorContext(context.Background(), "error migrando la base de datos", "error", err)
		panic(err)
	}
}

// SeedCategories crea categorías por defecto si la tabla está vacía.
func SeedCategories(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil {
		return fmt.Errorf("no se pudo contar categorías: %w", err)
	}
	if count > 0 {
		return nil
	}

	defaultCategories := []models.Category{
		{Name: "Electrónica", Description: "Dispositivos electrónicos y accesorios"},
		{Name: "Hogar", Description: "Artículos para el hogar"},
		{Name: "Ropa", Description: "Vestimenta y accesorios de moda"},
		{Name: "Deportes", Description: "Equipamiento deportivo"},
		{Name: "Libros", Description: "Libros, ebooks y material de lectura"},
	}

	if err := db.Create(&defaultCategories).Error; err != nil {
		return fmt.Errorf("no se pudieron crear categorías por defecto: %w", err)
	}

	slog.InfoContext(context.Background(), "categorías por defecto creadas", "count", len(defaultCategories))
	return nil
}
