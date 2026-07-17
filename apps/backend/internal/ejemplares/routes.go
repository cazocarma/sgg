package ejemplares

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct{ Pool *pgxpool.Pool }

// Register monta las rutas de ejemplares bajo el grupo dado.
func Register(rg *gin.RouterGroup, deps Deps) {
	repo := NewPgRepo(deps.Pool)
	h := handler{
		svc:           NewService(repo),
		sagSvc:        NewSagService(repo),
		diioSvc:       NewDiioService(repo),
		genealogiaSvc: NewGenealogiaService(repo),
	}

	rg.GET("/ejemplares", h.list)
	rg.GET("/ejemplares/:id", h.get)
	rg.POST("/ejemplares", h.create)
	rg.PUT("/ejemplares/:id", h.update)
	rg.GET("/ejemplares/:id/sag", h.getSag)
	rg.PUT("/ejemplares/:id/sag", h.putSag)
	rg.GET("/ejemplares/:id/diios", h.listDiios)
	rg.POST("/ejemplares/:id/diios/asignar", h.asignarDiio)
	rg.POST("/ejemplares/:id/diios/cambiar", h.cambiarDiio)
	rg.GET("/ejemplares/:id/genealogia", h.genealogia)
}
