package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sgg-backend/internal/config"
	"sgg-backend/internal/middleware"
)

// New construye el router. En tareas futuras se registran rutas bajo /api/v1.
func New(cfg config.Config) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", health)

	api := r.Group("/api/v1", middleware.RequireToken(cfg.APIToken))
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"pong": true})
	})

	return r
}
