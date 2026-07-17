package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, data any)      { c.JSON(http.StatusOK, data) }
func Created(c *gin.Context, data any) { c.JSON(http.StatusCreated, data) }
func NoContent(c *gin.Context)         { c.Status(http.StatusNoContent) }

// Collection responde una colección paginada.
func Collection(c *gin.Context, data any, p Page, total int) {
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"limit": p.Limit, "offset": p.Offset, "total": total},
	})
}

// Fail responde el envelope de error estándar.
func Fail(c *gin.Context, status int, code, mensaje string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "mensaje": mensaje}})
}
