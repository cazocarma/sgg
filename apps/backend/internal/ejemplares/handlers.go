package ejemplares

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"sgg-backend/internal/httpx"
)

// failFromErr mapea errores de dominio al envelope HTTP.
func failFromErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusNotFound, "no_encontrado", "no encontrado")
	case errors.Is(err, ErrConflict):
		httpx.Fail(c, http.StatusConflict, "conflicto", "ya existe un registro con esos datos")
	case errors.Is(err, ErrReferencia):
		httpx.Fail(c, http.StatusConflict, "referencia_invalida", "una referencia (id relacionado) no existe")
	case IsValidacion(err):
		httpx.Fail(c, http.StatusBadRequest, "validacion", err.Error())
	default:
		httpx.Fail(c, http.StatusInternalServerError, "interno", "error interno")
	}
}

// parseFiltro arma el Filtro a partir de los query params presentes; un campo
// queda en nil si el parámetro está ausente o si su valor no es válido.
func parseFiltro(c *gin.Context) Filtro {
	var f Filtro

	if v, ok := c.GetQuery("especie_id"); ok {
		if n, err := strconv.ParseInt(v, 10, 16); err == nil {
			especieID := int16(n)
			f.EspecieID = &especieID
		}
	}
	if v, ok := c.GetQuery("raza_id"); ok {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil {
			razaID := int32(n)
			f.RazaID = &razaID
		}
	}
	if v, ok := c.GetQuery("dueno_id"); ok {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil {
			duenoID := int32(n)
			f.DuenoID = &duenoID
		}
	}
	if v, ok := c.GetQuery("establecimiento_id"); ok {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil {
			establecimientoID := int32(n)
			f.EstablecimientoID = &establecimientoID
		}
	}
	if v, ok := c.GetQuery("estado"); ok {
		f.Estado = &v
	}
	if v, ok := c.GetQuery("estado_reproductivo"); ok {
		f.EstadoReproductivo = &v
	}
	if v, ok := c.GetQuery("con_diio"); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			f.ConDiio = &b
		}
	}
	if v, ok := c.GetQuery("buscar"); ok {
		f.Buscar = v
	}

	return f
}

type handler struct {
	svc           *Service
	sagSvc        *SagService
	diioSvc       *DiioService
	genealogiaSvc *GenealogiaService
}

func (h handler) list(c *gin.Context) {
	f := parseFiltro(c)
	page := httpx.ParsePage(c)

	items, total, err := h.svc.Listar(c.Request.Context(), f, page)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Collection(c, items, page, total)
}

// get responde la ficha completa del ejemplar (Task 10): datos base + bloque
// SAG (Task 8) + historial de DIIO (Task 9), ensamblados en una sola Ficha.
func (h handler) get(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	e, err := h.svc.Obtener(ctx, id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	sag, err := h.sagSvc.ObtenerSag(ctx, id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	diios, err := h.diioSvc.Historial(ctx, id)
	if err != nil {
		failFromErr(c, err)
		return
	}

	httpx.OK(c, EnsamblarFicha(e, sag, diios))
}

func (h handler) create(c *gin.Context) {
	var e Ejemplar
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Crear(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h handler) update(c *gin.Context) {
	var e Ejemplar
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	e.ID = c.Param("id")
	out, err := h.svc.Actualizar(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h handler) getSag(c *gin.Context) {
	sag, err := h.sagSvc.ObtenerSag(c.Request.Context(), c.Param("id"))
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, sag)
}

func (h handler) putSag(c *gin.Context) {
	var sag EjemplarSag
	if err := c.ShouldBindJSON(&sag); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	if err := h.sagSvc.GuardarSag(c.Request.Context(), c.Param("id"), sag); err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, sag)
}

func (h handler) listDiios(c *gin.Context) {
	items, err := h.diioSvc.Historial(c.Request.Context(), c.Param("id"))
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h handler) asignarDiio(c *gin.Context) {
	var d Diio
	if err := c.ShouldBindJSON(&d); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.diioSvc.Asignar(c.Request.Context(), c.Param("id"), d)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

// genealogia responde el árbol ascendente de genealogía del ejemplar
// (Task 10), hasta `niveles` generaciones (query param opcional; ver
// GenealogiaService.Ascendencia para el default/clamp).
func (h handler) genealogia(c *gin.Context) {
	niveles := 0
	if v, ok := c.GetQuery("niveles"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			niveles = n
		}
	}
	nodo, err := h.genealogiaSvc.Ascendencia(c.Request.Context(), c.Param("id"), niveles)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, nodo)
}

func (h handler) cambiarDiio(c *gin.Context) {
	var d Diio
	if err := c.ShouldBindJSON(&d); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.diioSvc.Cambiar(c.Request.Context(), c.Param("id"), d)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}
