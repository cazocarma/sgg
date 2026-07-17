package httpserver

import (
	"github.com/gin-gonic/gin"

	"sgg-backend/internal/config"
)

// New construye el router. En tareas futuras se registran rutas bajo /api/v1.
func New(cfg config.Config) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", health)

	api := r.Group("/api/v1")
	_ = api // rutas se agregan en fases siguientes
	_ = cfg

	return r
}
