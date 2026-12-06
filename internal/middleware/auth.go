// Package middleware contiene los middlewares de seguridad y utilidades.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuth valida el token JWT de la cabecera Authorization y guarda el usuario
// y el rol en el contexto para usarlos en los handlers.
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			// Validamos el método de firma.
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		// Asegurar que sea un access token.
		if t, _ := claims["type"].(string); t != "access" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "tipo de token inválido"})
			return
		}

		// Guardamos datos útiles en el contexto.
		c.Set("user_id", claims["sub"])
		c.Set("role", claims["role"])

		c.Next()
	}
}

// RequireRole permite restringir endpoints a un rol (ej. "admin").
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no autorizado"})
			return
		}
		c.Next()
	}
}
