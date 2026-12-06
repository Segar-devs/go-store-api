// Middleware que limita el tamaño del cuerpo de las peticiones.
// Protege contra envíos masivos que puedan agotar memoria (DoS).
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodyLimit limita el tamaño del cuerpo de peticiones POST/PUT/PATCH.
// maxBytes: tamaño máximo en bytes (ej. 1<<20 = 1 MB).
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
