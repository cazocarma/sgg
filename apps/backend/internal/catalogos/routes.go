package catalogos

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct{ Pool *pgxpool.Pool }

// Register monta las rutas de catálogos bajo el grupo dado.
func Register(rg *gin.RouterGroup, deps Deps) {
	repo := NewPgRepo(deps.Pool)

	esp := especieHandler{svc: NewEspecieService(repo)}
	rg.GET("/especies", esp.list)
	rg.GET("/especies/:id", esp.get)
	rg.POST("/especies", esp.create)
	rg.PUT("/especies/:id", esp.update)
	// raza, tipos-animal, duenos, establecimientos, productos-sanitarios: Tasks 4-5
}
