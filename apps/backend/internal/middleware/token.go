package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireToken exige que el header X-API-Token coincida con token. Si token
// (la configuración) viene vacío, rechaza toda solicitud (fail-closed) en vez
// de aceptar por accidente un header también vacío.
func RequireToken(token string) gin.HandlerFunc {
	want := []byte(token)
	empty := token == ""
	return func(c *gin.Context) {
		if empty {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o ausente"})
			return
		}
		got := []byte(c.GetHeader("X-API-Token"))
		if subtle.ConstantTimeCompare(got, want) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o ausente"})
			return
		}
		c.Next()
	}
}
