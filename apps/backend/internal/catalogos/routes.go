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

	rz := razaHandler{svc: NewRazaService(repo)}
	rg.GET("/razas", rz.list)
	rg.GET("/razas/:id", rz.get)
	rg.POST("/razas", rz.create)
	rg.PUT("/razas/:id", rz.update)

	tp := tipoHandler{svc: NewTipoAnimalService(repo)}
	rg.GET("/tipos-animal", tp.list)
	rg.GET("/tipos-animal/:id", tp.get)
	rg.POST("/tipos-animal", tp.create)
	rg.PUT("/tipos-animal/:id", tp.update)
	// duenos, establecimientos, productos-sanitarios: Task 5
}
