// Package handlers contiene los manejadores HTTP (endpoints).
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// jsonError envía una respuesta de error con estructura JSON consistente.
func jsonError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

// jsonOK envía una respuesta de éxito con datos.
func jsonOK(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

// notFound es el helper estándar para recursos inexistentes.
func notFound(c *gin.Context, msg string) {
	jsonError(c, http.StatusNotFound, msg)
}
