package catalogos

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

func parseID16(c *gin.Context) (int16, bool) {
	v, err := strconv.ParseInt(c.Param("id"), 10, 16)
	if err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "id inválido")
		return 0, false
	}
	return int16(v), true
}

func parseID32(c *gin.Context) (int32, bool) {
	v, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "id inválido")
		return 0, false
	}
	return int32(v), true
}

type especieHandler struct{ svc *EspecieService }

func (h especieHandler) list(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h especieHandler) get(c *gin.Context) {
	id, ok := parseID16(c)
	if !ok {
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, e)
}

func (h especieHandler) create(c *gin.Context) {
	var e Especie
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h especieHandler) update(c *gin.Context) {
	id, ok := parseID16(c)
	if !ok {
		return
	}
	var e Especie
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	e.ID = id
	out, err := h.svc.Update(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

type razaHandler struct{ svc *RazaService }

func (h razaHandler) list(c *gin.Context) {
	var especieID int16
	if v, err := strconv.ParseInt(c.Query("especie_id"), 10, 16); err == nil {
		especieID = int16(v)
	}
	items, err := h.svc.List(c.Request.Context(), especieID)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h razaHandler) get(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	r, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h razaHandler) create(c *gin.Context) {
	var r Raza
	if err := c.ShouldBindJSON(&r); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), r)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h razaHandler) update(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	var r Raza
	if err := c.ShouldBindJSON(&r); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	r.ID = id
	out, err := h.svc.Update(c.Request.Context(), r)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

type tipoHandler struct{ svc *TipoAnimalService }

func (h tipoHandler) list(c *gin.Context) {
	var especieID int16
	if v, err := strconv.ParseInt(c.Query("especie_id"), 10, 16); err == nil {
		especieID = int16(v)
	}
	items, err := h.svc.List(c.Request.Context(), especieID)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h tipoHandler) get(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	t, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, t)
}

func (h tipoHandler) create(c *gin.Context) {
	var t TipoAnimal
	if err := c.ShouldBindJSON(&t); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), t)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h tipoHandler) update(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	var t TipoAnimal
	if err := c.ShouldBindJSON(&t); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	t.ID = id
	out, err := h.svc.Update(c.Request.Context(), t)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

type duenoHandler struct{ svc *DuenoService }

func (h duenoHandler) list(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h duenoHandler) get(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	d, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, d)
}

func (h duenoHandler) create(c *gin.Context) {
	var d Dueno
	if err := c.ShouldBindJSON(&d); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), d)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h duenoHandler) update(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	var d Dueno
	if err := c.ShouldBindJSON(&d); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	d.ID = id
	out, err := h.svc.Update(c.Request.Context(), d)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

type establecimientoHandler struct{ svc *EstablecimientoService }

func (h establecimientoHandler) list(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h establecimientoHandler) get(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, e)
}

func (h establecimientoHandler) create(c *gin.Context) {
	var e Establecimiento
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h establecimientoHandler) update(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	var e Establecimiento
	if err := c.ShouldBindJSON(&e); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	e.ID = id
	out, err := h.svc.Update(c.Request.Context(), e)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}

type productoHandler struct{ svc *ProductoSanitarioService }

func (h productoHandler) list(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h productoHandler) get(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, p)
}

func (h productoHandler) create(c *gin.Context) {
	var p ProductoSanitario
	if err := c.ShouldBindJSON(&p); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	out, err := h.svc.Create(c.Request.Context(), p)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h productoHandler) update(c *gin.Context) {
	id, ok := parseID32(c)
	if !ok {
		return
	}
	var p ProductoSanitario
	if err := c.ShouldBindJSON(&p); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "validacion", "cuerpo inválido")
		return
	}
	p.ID = id
	out, err := h.svc.Update(c.Request.Context(), p)
	if err != nil {
		failFromErr(c, err)
		return
	}
	httpx.OK(c, out)
}
