// Package config carga la configuración de la aplicación desde variables de
// entorno, evitando dejar secretos (contraseñas, tokens) en el código.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config agrupa toda la configuración de la aplicación.
type Config struct {
	// Puerto HTTP donde escucha la API.
	Port string

	// Base de datos.
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT.
	JWTSecret string

	// CORS: orígenes permitidos separados por comas.
	// Ejemplo: "https://mistienda.com,https://admin.mistienda.com"
	// Por defecto "*" solo en desarrollo.
	CORSAllowedOrigins string
}

// Load lee la configuración desde variables de entorno. Si alguna falta,
// devuelve error para no arrancar con valores inseguros.
func Load() (*Config, error) {
	c := &Config{
		Port:               getenv("PORT", "8080"),
		DBHost:             os.Getenv("DB_HOST"),
		DBPort:             getenv("DB_PORT", "5432"),
		DBUser:             os.Getenv("DB_USER"),
		DBPassword:         os.Getenv("DB_PASSWORD"),
		DBName:             os.Getenv("DB_NAME"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		CORSAllowedOrigins: getenv("CORS_ALLOWED_ORIGINS", "*"),
	}

	// Validamos los campos obligatorios.
	switch "" {
	case c.DBHost:
		return nil, fmt.Errorf("falta DB_HOST en el entorno")
	case c.DBUser:
		return nil, fmt.Errorf("falta DB_USER en el entorno")
	case c.DBPassword:
		return nil, fmt.Errorf("falta DB_PASSWORD en el entorno")
	case c.DBName:
		return nil, fmt.Errorf("falta DB_NAME en el entorno")
	case c.JWTSecret:
		return nil, fmt.Errorf("falta JWT_SECRET en el entorno")
	}

	return c, nil
}

// AllowedOrigins devuelve la lista de orígenes permitidos para CORS.
func (c *Config) AllowedOrigins() []string {
	return strings.Split(c.CORSAllowedOrigins, ",")
}

// getenv devuelve el valor de la variable o un valor por defecto.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// DSN construye la cadena de conexión a PostgreSQL.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName,
	)
}
