package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"sgg-backend/internal/catalogos"
	"sgg-backend/internal/config"
	"sgg-backend/internal/ejemplares"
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
	catalogos.Register(api, catalogos.Deps{Pool: pool})
	ejemplares.Register(api, ejemplares.Deps{Pool: pool})

	return r
}
