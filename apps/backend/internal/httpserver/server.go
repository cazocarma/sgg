package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"sgg-backend/internal/config"
	"sgg-backend/internal/middleware"
)

// New construye el router. Las rutas de dominio se montan bajo /api/v1.
func New(cfg config.Config, pool *pgxpool.Pool) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", health)

	api := r.Group("/api/v1", middleware.RequireToken(cfg.APIToken))
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"pong": true})
	})
	// Las rutas de catálogos y ejemplares se registran en Task 3 y Task 7.
	_ = pool

	return r
}
