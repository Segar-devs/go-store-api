package handlers

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed docs/openapi.yaml
var openapiSpec []byte

//go:embed docs/swagger.html
var swaggerUI []byte

//go:embed docs/swagger-ui.css
var swaggerCSS []byte

//go:embed docs/swagger-ui-bundle.js
var swaggerJS []byte

//go:embed docs/swagger-init.js
var swaggerInit []byte

// CSP específica para Swagger: assets propios + estilos inline que inyecta la UI.
const swaggerCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; frame-ancestors 'none'"

// setupDocs registra la documentación interactiva (Swagger UI) y la spec OpenAPI.
// Endpoints públicos, pensados para revisión y pruebas manuales de la API.
func (r *Router) setupDocs(router *gin.Engine) {
	router.GET("/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", openapiSpec)
	})

	router.GET("/swagger", func(c *gin.Context) {
		c.Header("Content-Security-Policy", swaggerCSP)
		c.Data(http.StatusOK, "text/html; charset=utf-8", swaggerUI)
	})

	router.GET("/swagger/", func(c *gin.Context) {
		c.Header("Content-Security-Policy", swaggerCSP)
		c.Data(http.StatusOK, "text/html; charset=utf-8", swaggerUI)
	})

	router.GET("/swagger-assets/swagger-ui.css", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/css; charset=utf-8", swaggerCSS)
	})

	router.GET("/swagger-assets/swagger-ui-bundle.js", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/javascript; charset=utf-8", swaggerJS)
	})

	router.GET("/swagger-assets/swagger-init.js", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/javascript; charset=utf-8", swaggerInit)
	})
}
