# SGG P1 · Ejemplares + catálogos (backend/API) — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Construir la API REST del núcleo de dominio de SGG — catálogos (especie con flags, raza, tipo_animal, dueño, establecimiento, producto sanitario), ejemplares (alta/edición/ficha/listado faceteado), datos SAG por ejemplar, historial de DIIO con procedimiento de cambio de arete, y árbol de genealogía — sobre el esqueleto de P0.

**Architecture:** Backend Go/Gin en capas `handlers → services → repositories`, con servicios que dependen de **interfaces** de repositorio (tests unitarios con fakes; DB real solo en la verificación de integración). Nuevas migraciones forward-only crean el esquema `sgg`. El pool pgx se inyecta en el router. Envoltura JSON de respuesta/errores compartida.

**Tech Stack:** Go 1.25 (base "1.22+"), Gin, pgx/v5, Postgres 16. Sin nuevas dependencias externas salvo que una tarea lo indique.

## Global Constraints

- **Independencia total:** sin integraciones externas.
- **Capas:** `handlers → services → repositories`. La lógica de negocio vive solo en `services`. Los `services` dependen de **interfaces** de repositorio (no de `*pgxpool.Pool` directo), para permitir tests con fakes.
- **Go:** framework Gin, `pgx/v5`. Nunca `go build ./...`; verificar con `go test ./... && go vet ./...`. Mantener el árbol `gofmt`-clean (`gofmt -l` vacío).
- **Identidad:** `ejemplar.id` es uuid (PK, `gen_random_uuid()`). `codigo_interno` es el identificador humano, único, presente desde el nacimiento. El **DIIO NO es llave natural** y es opcional; su unicidad es un índice **parcial** solo sobre el DIIO vigente.
- **DIIO:** historial 1:N; a lo sumo **uno vigente** por ejemplar (`fecha_baja IS NULL`). El cambio de arete cierra el vigente y abre uno nuevo en **una transacción**.
- **Genealogía P1:** `padre_id` y `madre_id` referencian `sgg.ejemplar` (nullable). El vínculo a un toro de semen (`reproductor_genetico_id`) se agrega en **P2**, no aquí.
- **Migraciones:** forward-only, orden lexicográfico, self-registro en `meta.migracion`. Prefijo de fecha `202607170002__…`, `…0003__…`, etc.
- **Seguridad:** todas las rutas nuevas cuelgan del grupo `/api/v1` ya protegido por `X-API-Token`. Sin login.
- **Idioma:** mensajes de error visibles y prosa en español neutro (tuteo estándar, sin voseo). Identificadores/código en inglés.
- **Envoltura de respuesta:** éxito → el recurso/colección directo en el cuerpo (con `meta` de paginación en listados); error → `{"error":{"code":"<slug>","mensaje":"<texto>"}}` con el status HTTP adecuado.
- **Git:** rama `dev`. Commits con trailer `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.

---

## File Structure

```
apps/backend/
├── internal/
│   ├── httpx/                     NUEVO — helpers HTTP compartidos
│   │   ├── respond.go             OK/Created/NoContent/Fail + envelope de error
│   │   ├── respond_test.go
│   │   ├── paging.go              Page{Limit,Offset} + ParsePage
│   │   └── paging_test.go
│   ├── catalogos/                 NUEVO — paquete de catálogos (un archivo por entidad)
│   │   ├── models.go              structs: Especie, Raza, TipoAnimal, Dueno, Establecimiento, ProductoSanitario
│   │   ├── repo.go                interfaces Repo* + errores de dominio (ErrNotFound, ErrConflict)
│   │   ├── repo_pg.go             implementación pgx de todas las interfaces
│   │   ├── especie_service.go     + especie_service_test.go
│   │   ├── raza_service.go        + raza_service_test.go
│   │   ├── simple_service.go      dueno/establecimiento/producto/tipo (+ _test.go)
│   │   ├── handlers.go            handlers Gin de todos los catálogos
│   │   └── routes.go              Register(rg, deps)
│   ├── ejemplares/                NUEVO — paquete de ejemplares
│   │   ├── models.go              Ejemplar, EjemplarSag, Diio, Ficha, Filtro, GenealogiaNodo
│   │   ├── repo.go                interfaces Repo + errores
│   │   ├── repo_pg.go             implementación pgx
│   │   ├── service.go             alta/edición/ficha/listado + validaciones
│   │   ├── service_test.go
│   │   ├── diio_service.go        asignar/cambiar (transaccional) — invariante 1-vigente
│   │   ├── diio_service_test.go
│   │   ├── genealogia_service.go  árbol ascendente N niveles (corte por ciclos)
│   │   ├── genealogia_service_test.go
│   │   ├── handlers.go
│   │   └── routes.go
│   ├── httpserver/
│   │   └── server.go              MODIFICAR — New(cfg, pool) y montar routes de catálogos + ejemplares
│   └── db/pool.go                 (sin cambios)
├── cmd/server/main.go             MODIFICAR — pasar pool a httpserver.New
database/migrations/
└── 202607170002__dominio_p1.sql   NUEVO — catálogos + ejemplar + ejemplar_sag + ejemplar_diio
```

---

## Convenciones compartidas (referencia para todas las tareas)

**Envelope de error** (todas las rutas): en fallo, responder JSON `{"error":{"code":"<slug>","mensaje":"<texto español>"}}`. Slugs usados: `no_encontrado` (404), `conflicto` (409, p. ej. `codigo_interno` o DIIO duplicado), `validacion` (400), `interno` (500).

**Errores de dominio** (definidos en cada paquete `repo.go`): `var ErrNotFound = errors.New("no encontrado")`, `var ErrConflict = errors.New("conflicto")`. Los services los devuelven; los handlers los mapean a status/slug con un helper `httpx.FailFromErr`.

**Paginación:** listados aceptan `?limit=` (default 50, máx 200) y `?offset=` (default 0). Respuesta de colección: `{"data":[...],"meta":{"limit":L,"offset":O,"total":T}}`.

---

## Preludio

- [ ] **Step 0: Confirmar rama**

```bash
cd /c/Users/cazocar/Proyectos/sgg && git checkout dev && git rev-parse --abbrev-ref HEAD
```
Expected: `dev`.

---

### Task 1: Helpers HTTP compartidos (`httpx`) + inyección del pool

**Files:**
- Create: `apps/backend/internal/httpx/respond.go`, `apps/backend/internal/httpx/respond_test.go`
- Create: `apps/backend/internal/httpx/paging.go`, `apps/backend/internal/httpx/paging_test.go`
- Modify: `apps/backend/internal/httpserver/server.go`
- Modify: `apps/backend/cmd/server/main.go`

**Interfaces:**
- Produces: `httpx.OK(c *gin.Context, data any)`, `httpx.Created(c, data)`, `httpx.NoContent(c)`, `httpx.Collection(c, data any, p Page, total int)`, `httpx.Fail(c, status int, code, mensaje string)`.
- Produces: `httpx.Page{Limit, Offset int}`; `httpx.ParsePage(c *gin.Context) Page` (default limit 50, máx 200, offset ≥0).
- Modifies: `httpserver.New(cfg config.Config, pool *pgxpool.Pool) *gin.Engine` — nueva firma con pool; `cmd/server/main.go` pasa el pool.

- [ ] **Step 1: Test de `ParsePage` (falla)**

Create `apps/backend/internal/httpx/paging_test.go`:

```go
package httpx

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func ctxWithQuery(q string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?"+q, nil)
	return c
}

func TestParsePageDefaults(t *testing.T) {
	p := ParsePage(ctxWithQuery(""))
	if p.Limit != 50 || p.Offset != 0 {
		t.Fatalf("got %+v want {50 0}", p)
	}
}

func TestParsePageClampsAndParses(t *testing.T) {
	if p := ParsePage(ctxWithQuery("limit=999&offset=20")); p.Limit != 200 || p.Offset != 20 {
		t.Fatalf("clamp got %+v want {200 20}", p)
	}
	if p := ParsePage(ctxWithQuery("limit=-5&offset=-9")); p.Limit != 50 || p.Offset != 0 {
		t.Fatalf("neg got %+v want {50 0}", p)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/httpx/...`
Expected: FAIL (paquete inexistente).

- [ ] **Step 3: Implementar `paging.go`**

Create `apps/backend/internal/httpx/paging.go`:

```go
package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultLimit = 50
	maxLimit     = 200
)

type Page struct {
	Limit  int
	Offset int
}

func ParsePage(c *gin.Context) Page {
	p := Page{Limit: defaultLimit, Offset: 0}
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		p.Limit = v
		if p.Limit > maxLimit {
			p.Limit = maxLimit
		}
	}
	if v, err := strconv.Atoi(c.Query("offset")); err == nil && v > 0 {
		p.Offset = v
	}
	return p
}
```

- [ ] **Step 4: Implementar `respond.go`**

Create `apps/backend/internal/httpx/respond.go`:

```go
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
```

- [ ] **Step 5: Test de `respond` (envelope de error)**

Create `apps/backend/internal/httpx/respond_test.go`:

```go
package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFailEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Fail(c, http.StatusNotFound, "no_encontrado", "no existe")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status %d", w.Code)
	}
	var body map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["error"]["code"] != "no_encontrado" || body["error"]["mensaje"] != "no existe" {
		t.Fatalf("envelope %v", body)
	}
}
```

- [ ] **Step 6: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/httpx/...`
Expected: PASS.

- [ ] **Step 7: Inyectar el pool en el router**

Modify `apps/backend/internal/httpserver/server.go` — cambia la firma y guarda el pool para las rutas de dominio (que se montan en tareas siguientes). Reemplaza el cuerpo por:

```go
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
```

- [ ] **Step 8: Actualizar el test del server y `main.go`**

En `apps/backend/internal/httpserver/health_test.go`, actualiza las llamadas `New(config.Config{...})` a `New(config.Config{...}, nil)` (el pool no se usa en `/health` ni `/ping`).

Modify `apps/backend/cmd/server/main.go` — la línea `r := httpserver.New(cfg)` pasa a `r := httpserver.New(cfg, pool)`.

- [ ] **Step 9: Verificar todo**

Run: `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 10: Commit**

```bash
git add apps/backend/internal/httpx apps/backend/internal/httpserver apps/backend/cmd/server
git commit -m "feat(backend): helpers httpx (respond/paging) e inyección del pool en el router"
```

---

### Task 2: Migración del esquema de dominio P1

**Files:**
- Create: `database/migrations/202607170002__dominio_p1.sql`

**Interfaces:**
- Produces: tablas en el esquema `sgg`: `especie`, `raza`, `tipo_animal`, `dueno`, `establecimiento`, `producto_sanitario`, `ejemplar`, `ejemplar_sag`, `ejemplar_diio`, con índices (incl. únicos parciales de DIIO). Se valida por integración (Task 11); acá se revisa el SQL.

- [ ] **Step 1: Escribir la migración**

Create `database/migrations/202607170002__dominio_p1.sql`:

```sql
-- Catálogos -----------------------------------------------------------------
CREATE TABLE sgg.especie (
    id            smallserial PRIMARY KEY,
    codigo        text NOT NULL UNIQUE,
    nombre        text NOT NULL,
    usa_genetica  boolean NOT NULL DEFAULT false,
    usa_ia        boolean NOT NULL DEFAULT false,
    usa_diio      boolean NOT NULL DEFAULT false,
    activo        boolean NOT NULL DEFAULT true
);

CREATE TABLE sgg.raza (
    id          serial PRIMARY KEY,
    especie_id  smallint NOT NULL REFERENCES sgg.especie(id),
    nombre      text NOT NULL,
    activo      boolean NOT NULL DEFAULT true,
    UNIQUE (especie_id, nombre)
);

CREATE TABLE sgg.tipo_animal (
    id          serial PRIMARY KEY,
    especie_id  smallint NOT NULL REFERENCES sgg.especie(id),
    nombre      text NOT NULL,
    activo      boolean NOT NULL DEFAULT true,
    UNIQUE (especie_id, nombre)
);

CREATE TABLE sgg.dueno (
    id      serial PRIMARY KEY,
    nombre  text NOT NULL UNIQUE,
    activo  boolean NOT NULL DEFAULT true
);

CREATE TABLE sgg.establecimiento (
    id       serial PRIMARY KEY,
    nombre   text NOT NULL UNIQUE,
    rol_sag  text,
    activo   boolean NOT NULL DEFAULT true
);

CREATE TABLE sgg.producto_sanitario (
    id      serial PRIMARY KEY,
    nombre  text NOT NULL UNIQUE,
    tipo    text NOT NULL,           -- vacuna | antiparasitario | medicamento | otro
    activo  boolean NOT NULL DEFAULT true
);

-- Ejemplar ------------------------------------------------------------------
CREATE TABLE sgg.ejemplar (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo_interno       text NOT NULL UNIQUE,
    especie_id           smallint NOT NULL REFERENCES sgg.especie(id),
    raza_id              integer REFERENCES sgg.raza(id),
    tipo_id              integer REFERENCES sgg.tipo_animal(id),
    sexo                 text NOT NULL,             -- hembra | macho
    fecha_nacimiento     date,
    estado               text NOT NULL DEFAULT 'activo',   -- activo | vendido | muerto
    estado_reproductivo  text,                      -- vacia | prenada | lactancia | parida
    dueno_id             integer REFERENCES sgg.dueno(id),
    establecimiento_id   integer REFERENCES sgg.establecimiento(id),
    madre_id             uuid REFERENCES sgg.ejemplar(id),
    padre_id             uuid REFERENCES sgg.ejemplar(id),
    observaciones        text,
    creado_en            timestamptz NOT NULL DEFAULT now(),
    actualizado_en       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_ejemplar_especie ON sgg.ejemplar(especie_id);
CREATE INDEX ix_ejemplar_dueno   ON sgg.ejemplar(dueno_id);
CREATE INDEX ix_ejemplar_estado  ON sgg.ejemplar(estado);

-- Datos SAG (1:1) -----------------------------------------------------------
CREATE TABLE sgg.ejemplar_sag (
    ejemplar_id                 uuid PRIMARY KEY REFERENCES sgg.ejemplar(id) ON DELETE CASCADE,
    pabco                       boolean NOT NULL DEFAULT false,
    categoria                   text,
    establecimiento_nacimiento_id integer REFERENCES sgg.establecimiento(id),
    historial_anabolicos        text,
    existe_en_sag               boolean NOT NULL DEFAULT false,
    notas                       text
);

-- DIIO (historial 1:N) ------------------------------------------------------
CREATE TABLE sgg.ejemplar_diio (
    id               bigserial PRIMARY KEY,
    ejemplar_id      uuid NOT NULL REFERENCES sgg.ejemplar(id) ON DELETE CASCADE,
    diio_completo    text NOT NULL,
    diio_sag         text,
    diio_formateado  text,
    fecha_asignacion date NOT NULL DEFAULT current_date,
    fecha_baja       date,
    motivo           text NOT NULL,   -- asignacion | caida_arete | reemplazo | correccion_sag
    observaciones    text
);
-- A lo sumo un DIIO vigente por ejemplar
CREATE UNIQUE INDEX ux_diio_vigente_por_ejemplar
    ON sgg.ejemplar_diio(ejemplar_id) WHERE fecha_baja IS NULL;
-- Un DIIO vigente no puede repetirse entre ejemplares
CREATE UNIQUE INDEX ux_diio_completo_vigente
    ON sgg.ejemplar_diio(diio_completo) WHERE fecha_baja IS NULL;
CREATE INDEX ix_diio_ejemplar ON sgg.ejemplar_diio(ejemplar_id);
```

- [ ] **Step 2: Sanidad léxica del nombre**

Verifica que el archivo ordena después de `202607170001__init_meta.sql`:

Run: `ls database/migrations/`
Expected: los dos archivos en orden `…0001…`, `…0002…`.

- [ ] **Step 3: Commit**

```bash
git add database/migrations/202607170002__dominio_p1.sql
git commit -m "feat(db): migración P1 — catálogos, ejemplar, ejemplar_sag, ejemplar_diio"
```

---

### Task 3: Catálogo `especie` (fija el patrón CRUD)

**Files:**
- Create: `apps/backend/internal/catalogos/models.go`
- Create: `apps/backend/internal/catalogos/repo.go`
- Create: `apps/backend/internal/catalogos/repo_pg.go`
- Create: `apps/backend/internal/catalogos/especie_service.go`, `apps/backend/internal/catalogos/especie_service_test.go`
- Create: `apps/backend/internal/catalogos/handlers.go` (con los handlers de especie; se amplía en Tasks 4-5)
- Create: `apps/backend/internal/catalogos/routes.go`
- Modify: `apps/backend/internal/httpserver/server.go` (montar rutas de catálogos)

**Interfaces:**
- Produces: `catalogos.Especie{ID int16; Codigo, Nombre string; UsaGenetica, UsaIA, UsaDiio, Activo bool}`.
- Produces: `catalogos.EspecieRepo` interface: `List(ctx) ([]Especie, error)`, `Get(ctx, id int16) (Especie, error)`, `Create(ctx, Especie) (Especie, error)`, `Update(ctx, Especie) (Especie, error)`. `Get` devuelve `ErrNotFound` si no existe; `Create/Update` devuelven `ErrConflict` en violación de unicidad.
- Produces: `catalogos.EspecieService` con validación (`codigo`/`nombre` no vacíos) sobre la interfaz repo.
- Produces: `catalogos.Deps{Pool *pgxpool.Pool}` y `catalogos.Register(rg *gin.RouterGroup, deps Deps)` que monta `/especies` (GET list, GET/:id, POST, PUT/:id).
- Produces: `catalogos.ErrNotFound`, `catalogos.ErrConflict`.

- [ ] **Step 1: Test del service (falla)**

Create `apps/backend/internal/catalogos/especie_service_test.go`:

```go
package catalogos

import (
	"context"
	"errors"
	"testing"
)

type fakeEspecieRepo struct {
	items  map[int16]Especie
	nextID int16
	create func(Especie) (Especie, error)
}

func newFakeEspecieRepo() *fakeEspecieRepo {
	return &fakeEspecieRepo{items: map[int16]Especie{}, nextID: 1}
}
func (f *fakeEspecieRepo) List(context.Context) ([]Especie, error) {
	var out []Especie
	for _, e := range f.items {
		out = append(out, e)
	}
	return out, nil
}
func (f *fakeEspecieRepo) Get(_ context.Context, id int16) (Especie, error) {
	e, ok := f.items[id]
	if !ok {
		return Especie{}, ErrNotFound
	}
	return e, nil
}
func (f *fakeEspecieRepo) Create(_ context.Context, e Especie) (Especie, error) {
	if f.create != nil {
		return f.create(e)
	}
	e.ID = f.nextID
	f.nextID++
	f.items[e.ID] = e
	return e, nil
}
func (f *fakeEspecieRepo) Update(_ context.Context, e Especie) (Especie, error) {
	if _, ok := f.items[e.ID]; !ok {
		return Especie{}, ErrNotFound
	}
	f.items[e.ID] = e
	return e, nil
}

func TestEspecieCreateValida(t *testing.T) {
	svc := NewEspecieService(newFakeEspecieRepo())
	if _, err := svc.Create(context.Background(), Especie{Codigo: "", Nombre: "Bovino"}); err == nil {
		t.Fatal("esperaba error de validación por codigo vacío")
	}
	e, err := svc.Create(context.Background(), Especie{Codigo: "bovino", Nombre: "Bovino", UsaGenetica: true})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.ID == 0 || !e.UsaGenetica {
		t.Fatalf("creado inválido: %+v", e)
	}
}

func TestEspecieCreateConflicto(t *testing.T) {
	repo := newFakeEspecieRepo()
	repo.create = func(Especie) (Especie, error) { return Especie{}, ErrConflict }
	svc := NewEspecieService(repo)
	_, err := svc.Create(context.Background(), Especie{Codigo: "bovino", Nombre: "Bovino"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/catalogos/...`
Expected: FAIL (paquete/símbolos inexistentes).

- [ ] **Step 3: Implementar `models.go`, `repo.go`, `especie_service.go`**

Create `apps/backend/internal/catalogos/models.go`:

```go
package catalogos

type Especie struct {
	ID          int16  `json:"id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	UsaGenetica bool   `json:"usa_genetica"`
	UsaIA       bool   `json:"usa_ia"`
	UsaDiio     bool   `json:"usa_diio"`
	Activo      bool   `json:"activo"`
}

type Raza struct {
	ID        int32  `json:"id"`
	EspecieID int16  `json:"especie_id"`
	Nombre    string `json:"nombre"`
	Activo    bool   `json:"activo"`
}

type TipoAnimal struct {
	ID        int32  `json:"id"`
	EspecieID int16  `json:"especie_id"`
	Nombre    string `json:"nombre"`
	Activo    bool   `json:"activo"`
}

type Dueno struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
}

type Establecimiento struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	RolSag string `json:"rol_sag"`
	Activo bool   `json:"activo"`
}

type ProductoSanitario struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
	Activo bool   `json:"activo"`
}
```

Create `apps/backend/internal/catalogos/repo.go`:

```go
package catalogos

import (
	"context"
	"errors"
)

var (
	ErrNotFound = errors.New("no encontrado")
	ErrConflict = errors.New("conflicto")
)

type EspecieRepo interface {
	List(ctx context.Context) ([]Especie, error)
	Get(ctx context.Context, id int16) (Especie, error)
	Create(ctx context.Context, e Especie) (Especie, error)
	Update(ctx context.Context, e Especie) (Especie, error)
}

type RazaRepo interface {
	List(ctx context.Context, especieID int16) ([]Raza, error)
	Get(ctx context.Context, id int32) (Raza, error)
	Create(ctx context.Context, r Raza) (Raza, error)
	Update(ctx context.Context, r Raza) (Raza, error)
}

type TipoAnimalRepo interface {
	List(ctx context.Context, especieID int16) ([]TipoAnimal, error)
	Get(ctx context.Context, id int32) (TipoAnimal, error)
	Create(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
	Update(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
}

type DuenoRepo interface {
	List(ctx context.Context) ([]Dueno, error)
	Get(ctx context.Context, id int32) (Dueno, error)
	Create(ctx context.Context, d Dueno) (Dueno, error)
	Update(ctx context.Context, d Dueno) (Dueno, error)
}

type EstablecimientoRepo interface {
	List(ctx context.Context) ([]Establecimiento, error)
	Get(ctx context.Context, id int32) (Establecimiento, error)
	Create(ctx context.Context, e Establecimiento) (Establecimiento, error)
	Update(ctx context.Context, e Establecimiento) (Establecimiento, error)
}

type ProductoSanitarioRepo interface {
	List(ctx context.Context) ([]ProductoSanitario, error)
	Get(ctx context.Context, id int32) (ProductoSanitario, error)
	Create(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
	Update(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
}
```

Create `apps/backend/internal/catalogos/especie_service.go`:

```go
package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type EspecieService struct{ repo EspecieRepo }

func NewEspecieService(r EspecieRepo) *EspecieService { return &EspecieService{repo: r} }

func (s *EspecieService) List(ctx context.Context) ([]Especie, error) { return s.repo.List(ctx) }

func (s *EspecieService) Get(ctx context.Context, id int16) (Especie, error) {
	return s.repo.Get(ctx, id)
}

func validarEspecie(e Especie) error {
	if strings.TrimSpace(e.Codigo) == "" {
		return fmt.Errorf("%w: el código es obligatorio", errValidacion)
	}
	if strings.TrimSpace(e.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *EspecieService) Create(ctx context.Context, e Especie) (Especie, error) {
	if err := validarEspecie(e); err != nil {
		return Especie{}, err
	}
	e.Activo = true
	return s.repo.Create(ctx, e)
}

func (s *EspecieService) Update(ctx context.Context, e Especie) (Especie, error) {
	if err := validarEspecie(e); err != nil {
		return Especie{}, err
	}
	return s.repo.Update(ctx, e)
}
```

Add to `apps/backend/internal/catalogos/repo.go` (junto a los otros errores):

```go
var errValidacion = errors.New("validación")

// ErrValidacion expone el error de validación para el mapeo HTTP.
func IsValidacion(err error) bool { return errors.Is(err, errValidacion) }
```

- [ ] **Step 4: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/catalogos/...`
Expected: PASS.

- [ ] **Step 5: Implementar `repo_pg.go` (especie), `handlers.go`, `routes.go`**

Create `apps/backend/internal/catalogos/repo_pg.go`:

```go
package catalogos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgRepo struct{ pool *pgxpool.Pool }

func NewPgRepo(pool *pgxpool.Pool) *PgRepo { return &PgRepo{pool: pool} }

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// --- Especie ---

func (r *PgRepo) List(ctx context.Context) ([]Especie, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, codigo, nombre, usa_genetica, usa_ia, usa_diio, activo
		FROM sgg.especie ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Especie
	for rows.Next() {
		var e Especie
		if err := rows.Scan(&e.ID, &e.Codigo, &e.Nombre, &e.UsaGenetica, &e.UsaIA, &e.UsaDiio, &e.Activo); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PgRepo) Get(ctx context.Context, id int16) (Especie, error) {
	var e Especie
	err := r.pool.QueryRow(ctx, `SELECT id, codigo, nombre, usa_genetica, usa_ia, usa_diio, activo
		FROM sgg.especie WHERE id=$1`, id).
		Scan(&e.ID, &e.Codigo, &e.Nombre, &e.UsaGenetica, &e.UsaIA, &e.UsaDiio, &e.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Especie{}, ErrNotFound
	}
	return e, err
}

func (r *PgRepo) Create(ctx context.Context, e Especie) (Especie, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.especie (codigo, nombre, usa_genetica, usa_ia, usa_diio, activo)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		e.Codigo, e.Nombre, e.UsaGenetica, e.UsaIA, e.UsaDiio, e.Activo).Scan(&e.ID)
	if isUnique(err) {
		return Especie{}, ErrConflict
	}
	return e, err
}

func (r *PgRepo) Update(ctx context.Context, e Especie) (Especie, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.especie
		SET codigo=$2, nombre=$3, usa_genetica=$4, usa_ia=$5, usa_diio=$6, activo=$7 WHERE id=$1`,
		e.ID, e.Codigo, e.Nombre, e.UsaGenetica, e.UsaIA, e.UsaDiio, e.Activo)
	if isUnique(err) {
		return Especie{}, ErrConflict
	}
	if err != nil {
		return Especie{}, err
	}
	if ct.RowsAffected() == 0 {
		return Especie{}, ErrNotFound
	}
	return e, nil
}
```

Create `apps/backend/internal/catalogos/handlers.go`:

```go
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
```

Create `apps/backend/internal/catalogos/routes.go`:

```go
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
```

- [ ] **Step 6: Montar en el server**

Modify `apps/backend/internal/httpserver/server.go` — importa `"sgg-backend/internal/catalogos"`, elimina `_ = pool`, y tras la ruta `ping` agrega:

```go
	catalogos.Register(api, catalogos.Deps{Pool: pool})
```

- [ ] **Step 7: Verificar**

Run: `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add apps/backend/internal/catalogos apps/backend/internal/httpserver/server.go
git commit -m "feat(catalogos): CRUD de especie (patrón repo/service/handler) montado en /api/v1"
```

---

### Task 4: Catálogos `raza` y `tipo_animal` (dependientes de especie)

**Files:**
- Modify: `apps/backend/internal/catalogos/repo_pg.go` (métodos Raza + TipoAnimal)
- Create: `apps/backend/internal/catalogos/raza_service.go`, `apps/backend/internal/catalogos/raza_service_test.go`
- Create: `apps/backend/internal/catalogos/tipo_service.go` (TipoAnimalService)
- Modify: `apps/backend/internal/catalogos/handlers.go` (handlers raza + tipo)
- Modify: `apps/backend/internal/catalogos/routes.go`

**Interfaces:**
- Produces: `RazaService`/`TipoAnimalService` con `List(ctx, especieID int16)`, `Get`, `Create`, `Update`; validan `nombre` no vacío y `especie_id > 0`.
- Produces rutas: `GET /razas?especie_id=`, `GET /razas/:id`, `POST /razas`, `PUT /razas/:id`; ídem `/tipos-animal`.

- [ ] **Step 1: Test de `RazaService` (falla)**

Create `apps/backend/internal/catalogos/raza_service_test.go`:

```go
package catalogos

import (
	"context"
	"testing"
)

type fakeRazaRepo struct {
	items  map[int32]Raza
	nextID int32
}

func newFakeRazaRepo() *fakeRazaRepo { return &fakeRazaRepo{items: map[int32]Raza{}, nextID: 1} }
func (f *fakeRazaRepo) List(_ context.Context, especieID int16) ([]Raza, error) {
	var out []Raza
	for _, r := range f.items {
		if r.EspecieID == especieID {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeRazaRepo) Get(_ context.Context, id int32) (Raza, error) {
	r, ok := f.items[id]
	if !ok {
		return Raza{}, ErrNotFound
	}
	return r, nil
}
func (f *fakeRazaRepo) Create(_ context.Context, r Raza) (Raza, error) {
	r.ID = f.nextID
	f.nextID++
	f.items[r.ID] = r
	return r, nil
}
func (f *fakeRazaRepo) Update(_ context.Context, r Raza) (Raza, error) {
	if _, ok := f.items[r.ID]; !ok {
		return Raza{}, ErrNotFound
	}
	f.items[r.ID] = r
	return r, nil
}

func TestRazaCreateValida(t *testing.T) {
	svc := NewRazaService(newFakeRazaRepo())
	if _, err := svc.Create(context.Background(), Raza{EspecieID: 0, Nombre: "Angus"}); err == nil {
		t.Fatal("esperaba error por especie_id inválido")
	}
	if _, err := svc.Create(context.Background(), Raza{EspecieID: 1, Nombre: " "}); err == nil {
		t.Fatal("esperaba error por nombre vacío")
	}
	r, err := svc.Create(context.Background(), Raza{EspecieID: 1, Nombre: "Angus Rojo"})
	if err != nil || r.ID == 0 || !r.Activo {
		t.Fatalf("creado inválido: %+v err=%v", r, err)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/catalogos/... -run Raza`
Expected: FAIL.

- [ ] **Step 3: Implementar `raza_service.go` y `tipo_service.go`**

Create `apps/backend/internal/catalogos/raza_service.go`:

```go
package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type RazaService struct{ repo RazaRepo }

func NewRazaService(r RazaRepo) *RazaService { return &RazaService{repo: r} }

func (s *RazaService) List(ctx context.Context, especieID int16) ([]Raza, error) {
	return s.repo.List(ctx, especieID)
}
func (s *RazaService) Get(ctx context.Context, id int32) (Raza, error) { return s.repo.Get(ctx, id) }

func validarRaza(r Raza) error {
	if r.EspecieID <= 0 {
		return fmt.Errorf("%w: especie_id es obligatorio", errValidacion)
	}
	if strings.TrimSpace(r.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *RazaService) Create(ctx context.Context, r Raza) (Raza, error) {
	if err := validarRaza(r); err != nil {
		return Raza{}, err
	}
	r.Activo = true
	return s.repo.Create(ctx, r)
}
func (s *RazaService) Update(ctx context.Context, r Raza) (Raza, error) {
	if err := validarRaza(r); err != nil {
		return Raza{}, err
	}
	return s.repo.Update(ctx, r)
}
```

Create `apps/backend/internal/catalogos/tipo_service.go`:

```go
package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type TipoAnimalService struct{ repo TipoAnimalRepo }

func NewTipoAnimalService(r TipoAnimalRepo) *TipoAnimalService { return &TipoAnimalService{repo: r} }

func (s *TipoAnimalService) List(ctx context.Context, especieID int16) ([]TipoAnimal, error) {
	return s.repo.List(ctx, especieID)
}
func (s *TipoAnimalService) Get(ctx context.Context, id int32) (TipoAnimal, error) {
	return s.repo.Get(ctx, id)
}

func validarTipo(t TipoAnimal) error {
	if t.EspecieID <= 0 {
		return fmt.Errorf("%w: especie_id es obligatorio", errValidacion)
	}
	if strings.TrimSpace(t.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *TipoAnimalService) Create(ctx context.Context, t TipoAnimal) (TipoAnimal, error) {
	if err := validarTipo(t); err != nil {
		return TipoAnimal{}, err
	}
	t.Activo = true
	return s.repo.Create(ctx, t)
}
func (s *TipoAnimalService) Update(ctx context.Context, t TipoAnimal) (TipoAnimal, error) {
	if err := validarTipo(t); err != nil {
		return TipoAnimal{}, err
	}
	return s.repo.Update(ctx, t)
}
```

- [ ] **Step 4: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/catalogos/... -run Raza`
Expected: PASS.

- [ ] **Step 5: Implementar métodos pgx (raza + tipo) en `repo_pg.go`**

Add to `apps/backend/internal/catalogos/repo_pg.go`:

```go
// --- Raza ---

func (r *PgRepo) ListRaza(ctx context.Context, especieID int16) ([]Raza, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, especie_id, nombre, activo
		FROM sgg.raza WHERE ($1 = 0 OR especie_id = $1) ORDER BY nombre`, especieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Raza
	for rows.Next() {
		var x Raza
		if err := rows.Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetRaza(ctx context.Context, id int32) (Raza, error) {
	var x Raza
	err := r.pool.QueryRow(ctx, `SELECT id, especie_id, nombre, activo FROM sgg.raza WHERE id=$1`, id).
		Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Raza{}, ErrNotFound
	}
	return x, err
}

func (r *PgRepo) CreateRaza(ctx context.Context, x Raza) (Raza, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.raza (especie_id, nombre, activo)
		VALUES ($1,$2,$3) RETURNING id`, x.EspecieID, x.Nombre, x.Activo).Scan(&x.ID)
	if isUnique(err) {
		return Raza{}, ErrConflict
	}
	return x, err
}

func (r *PgRepo) UpdateRaza(ctx context.Context, x Raza) (Raza, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.raza SET especie_id=$2, nombre=$3, activo=$4 WHERE id=$1`,
		x.ID, x.EspecieID, x.Nombre, x.Activo)
	if isUnique(err) {
		return Raza{}, ErrConflict
	}
	if err != nil {
		return Raza{}, err
	}
	if ct.RowsAffected() == 0 {
		return Raza{}, ErrNotFound
	}
	return x, nil
}

// --- TipoAnimal ---

func (r *PgRepo) ListTipo(ctx context.Context, especieID int16) ([]TipoAnimal, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, especie_id, nombre, activo
		FROM sgg.tipo_animal WHERE ($1 = 0 OR especie_id = $1) ORDER BY nombre`, especieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TipoAnimal
	for rows.Next() {
		var x TipoAnimal
		if err := rows.Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetTipo(ctx context.Context, id int32) (TipoAnimal, error) {
	var x TipoAnimal
	err := r.pool.QueryRow(ctx, `SELECT id, especie_id, nombre, activo FROM sgg.tipo_animal WHERE id=$1`, id).
		Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return TipoAnimal{}, ErrNotFound
	}
	return x, err
}

func (r *PgRepo) CreateTipo(ctx context.Context, x TipoAnimal) (TipoAnimal, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.tipo_animal (especie_id, nombre, activo)
		VALUES ($1,$2,$3) RETURNING id`, x.EspecieID, x.Nombre, x.Activo).Scan(&x.ID)
	if isUnique(err) {
		return TipoAnimal{}, ErrConflict
	}
	return x, err
}

func (r *PgRepo) UpdateTipo(ctx context.Context, x TipoAnimal) (TipoAnimal, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.tipo_animal SET especie_id=$2, nombre=$3, activo=$4 WHERE id=$1`,
		x.ID, x.EspecieID, x.Nombre, x.Activo)
	if isUnique(err) {
		return TipoAnimal{}, ErrConflict
	}
	if err != nil {
		return TipoAnimal{}, err
	}
	if ct.RowsAffected() == 0 {
		return TipoAnimal{}, ErrNotFound
	}
	return x, nil
}
```

> Nota: los métodos de Raza/Tipo usan nombres sufijados (`ListRaza`, `GetTipo`, …) porque `PgRepo` implementa varias interfaces en un mismo tipo. Ajusta las interfaces `RazaRepo`/`TipoAnimalRepo` para que sus métodos se llamen `ListRaza/GetRaza/CreateRaza/UpdateRaza` y `ListTipo/GetTipo/CreateTipo/UpdateTipo` respectivamente (renombra en `repo.go` los métodos de esas dos interfaces), y actualiza los fakes de test (`fakeRazaRepo`) y los services para invocar esos nombres. `EspecieRepo`/`DuenoRepo` mantienen `List/Get/Create/Update` sin sufijo salvo colisión; si hay colisión de firma en `PgRepo`, sufija también. Deja el código compilando (`go vet`).

- [ ] **Step 6: Handlers y rutas de raza + tipo**

Add to `apps/backend/internal/catalogos/handlers.go` los handlers `razaHandler` y `tipoHandler` (list con query `especie_id`, get/create/update), siguiendo exactamente la forma de `especieHandler` pero con `parseID32`, y leyendo `especie_id` en list vía `strconv.ParseInt(c.Query("especie_id"),10,16)` (0 si ausente/ inválido). Registra en `routes.go`:

```go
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
```

Handler `list` de raza (referencia exacta a implementar):

```go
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
// get/create/update: idénticos en forma a especieHandler pero con parseID32 y tipo Raza.
```

(Implementa `get`, `create`, `update` de raza y los cuatro de tipo con la misma estructura mostrada para especie, sustituyendo tipo y service.)

- [ ] **Step 7: Verificar**

Run: `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add apps/backend/internal/catalogos
git commit -m "feat(catalogos): CRUD de raza y tipo_animal (dependientes de especie)"
```

---

### Task 5: Catálogos simples `dueno`, `establecimiento`, `producto_sanitario`

**Files:**
- Modify: `apps/backend/internal/catalogos/repo_pg.go` (métodos de los tres)
- Create: `apps/backend/internal/catalogos/simple_service.go`, `apps/backend/internal/catalogos/simple_service_test.go`
- Modify: `apps/backend/internal/catalogos/handlers.go`, `apps/backend/internal/catalogos/routes.go`

**Interfaces:**
- Produces: `DuenoService`, `EstablecimientoService`, `ProductoSanitarioService` con `List/Get/Create/Update` (validan `nombre` no vacío; producto valida `tipo` ∈ {vacuna,antiparasitario,medicamento,otro}).
- Produces rutas: `/duenos`, `/establecimientos`, `/productos-sanitarios` (GET list, GET/:id, POST, PUT/:id).

- [ ] **Step 1: Test (falla)** — `simple_service_test.go` con fakes para Dueno y validación de `tipo` de producto:

```go
package catalogos

import (
	"context"
	"testing"
)

type fakeDuenoRepo struct {
	items  map[int32]Dueno
	nextID int32
}

func newFakeDuenoRepo() *fakeDuenoRepo { return &fakeDuenoRepo{items: map[int32]Dueno{}, nextID: 1} }
func (f *fakeDuenoRepo) List(context.Context) ([]Dueno, error) {
	var o []Dueno
	for _, d := range f.items {
		o = append(o, d)
	}
	return o, nil
}
func (f *fakeDuenoRepo) Get(_ context.Context, id int32) (Dueno, error) {
	d, ok := f.items[id]
	if !ok {
		return Dueno{}, ErrNotFound
	}
	return d, nil
}
func (f *fakeDuenoRepo) Create(_ context.Context, d Dueno) (Dueno, error) {
	d.ID = f.nextID
	f.nextID++
	f.items[d.ID] = d
	return d, nil
}
func (f *fakeDuenoRepo) Update(_ context.Context, d Dueno) (Dueno, error) {
	if _, ok := f.items[d.ID]; !ok {
		return Dueno{}, ErrNotFound
	}
	f.items[d.ID] = d
	return d, nil
}

func TestDuenoCreateValida(t *testing.T) {
	svc := NewDuenoService(newFakeDuenoRepo())
	if _, err := svc.Create(context.Background(), Dueno{Nombre: " "}); err == nil {
		t.Fatal("esperaba error por nombre vacío")
	}
	d, err := svc.Create(context.Background(), Dueno{Nombre: "Arturo"})
	if err != nil || d.ID == 0 || !d.Activo {
		t.Fatalf("creado inválido: %+v err=%v", d, err)
	}
}

func TestProductoTipoValido(t *testing.T) {
	if err := validarProducto(ProductoSanitario{Nombre: "X", Tipo: "cualquiera"}); err == nil {
		t.Fatal("esperaba error por tipo inválido")
	}
	if err := validarProducto(ProductoSanitario{Nombre: "COVEXIN 10", Tipo: "vacuna"}); err != nil {
		t.Fatalf("tipo válido rechazado: %v", err)
	}
}
```

- [ ] **Step 2: Verificar que falla** — `go test ./internal/catalogos/... -run 'Dueno|Producto'` → FAIL.

- [ ] **Step 3: Implementar `simple_service.go`** con los tres services. `DuenoRepo`/`EstablecimientoRepo`/`ProductoSanitarioRepo` usan métodos sufijados en `PgRepo` (`ListDueno`, etc.) — ajusta las interfaces en `repo.go` a esos nombres. Validaciones: nombre no vacío (todos); `validarProducto` además exige `Tipo ∈ {vacuna, antiparasitario, medicamento, otro}`. Cada `Create` fija `Activo=true`.

```go
package catalogos

import (
	"context"
	"fmt"
	"strings"
)

var tiposProducto = map[string]bool{"vacuna": true, "antiparasitario": true, "medicamento": true, "otro": true}

type DuenoService struct{ repo DuenoRepo }

func NewDuenoService(r DuenoRepo) *DuenoService { return &DuenoService{repo: r} }
func (s *DuenoService) List(ctx context.Context) ([]Dueno, error) { return s.repo.ListDueno(ctx) }
func (s *DuenoService) Get(ctx context.Context, id int32) (Dueno, error) {
	return s.repo.GetDueno(ctx, id)
}
func (s *DuenoService) Create(ctx context.Context, d Dueno) (Dueno, error) {
	if strings.TrimSpace(d.Nombre) == "" {
		return Dueno{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	d.Activo = true
	return s.repo.CreateDueno(ctx, d)
}
func (s *DuenoService) Update(ctx context.Context, d Dueno) (Dueno, error) {
	if strings.TrimSpace(d.Nombre) == "" {
		return Dueno{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return s.repo.UpdateDueno(ctx, d)
}

// EstablecimientoService: idéntico a DuenoService, tipo Establecimiento, métodos *Establecimiento.
// ProductoSanitarioService: idéntico, pero Create/Update llaman validarProducto primero.

func validarProducto(p ProductoSanitario) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	if !tiposProducto[p.Tipo] {
		return fmt.Errorf("%w: tipo inválido (vacuna|antiparasitario|medicamento|otro)", errValidacion)
	}
	return nil
}
```

(Implementa `EstablecimientoService` y `ProductoSanitarioService` completos siguiendo el mismo cuerpo, con sus structs y métodos de repo sufijados.)

Ajusta las interfaces en `repo.go`: `DuenoRepo{ListDueno,GetDueno,CreateDueno,UpdateDueno}`, `EstablecimientoRepo{ListEstablecimiento,...}`, `ProductoSanitarioRepo{ListProducto,...}`.

- [ ] **Step 4: Verificar que pasa** — `go test ./internal/catalogos/... -run 'Dueno|Producto'` → PASS.

- [ ] **Step 5: Implementar métodos pgx de los tres** en `repo_pg.go` (`ListDueno/GetDueno/CreateDueno/UpdateDueno` sobre `sgg.dueno`; `*Establecimiento` sobre `sgg.establecimiento` incluyendo `rol_sag`; `*Producto` sobre `sgg.producto_sanitario` incluyendo `tipo`), con el mismo manejo de `isUnique`→`ErrConflict`, `pgx.ErrNoRows`→`ErrNotFound`, `RowsAffected()==0`→`ErrNotFound`, mostrado en Tasks 3-4.

- [ ] **Step 6: Handlers y rutas** de los tres en `handlers.go`/`routes.go`, con `parseID32`, montando `/duenos`, `/establecimientos`, `/productos-sanitarios`.

- [ ] **Step 7: Verificar** — `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 8: Commit**

```bash
git add apps/backend/internal/catalogos
git commit -m "feat(catalogos): CRUD de dueno, establecimiento y producto_sanitario"
```

---

### Task 6: Ejemplar — repo + service (alta/edición/ficha)

**Files:**
- Create: `apps/backend/internal/ejemplares/models.go`
- Create: `apps/backend/internal/ejemplares/repo.go`
- Create: `apps/backend/internal/ejemplares/repo_pg.go`
- Create: `apps/backend/internal/ejemplares/service.go`, `apps/backend/internal/ejemplares/service_test.go`

**Interfaces:**
- Produces: `ejemplares.Ejemplar` (campos del spec §4.2; `ID uuid.UUID`-como-`string`, `CodigoInterno`, `EspecieID int16`, punteros nullable para `RazaID *int32`, `TipoID *int32`, `FechaNacimiento *time.Time`, `EstadoReproductivo *string`, `DuenoID *int32`, `EstablecimientoID *int32`, `MadreID *string`, `PadreID *string`, `Sexo`, `Estado`, `Observaciones`).
- Produces: `ejemplares.Repo` interface: `Create(ctx, Ejemplar) (Ejemplar, error)`, `Update(ctx, Ejemplar) (Ejemplar, error)`, `GetByID(ctx, id string) (Ejemplar, error)`, `List(ctx, Filtro, httpx.Page) ([]Ejemplar, int, error)`. Errores `ErrNotFound`, `ErrConflict`, `errValidacion`.
- Produces: `ejemplares.Service` con validaciones: `codigo_interno` no vacío; `sexo ∈ {hembra,macho}`; `estado ∈ {activo,vendido,muerto}`; `especie_id > 0`. Genera `Estado="activo"` por defecto en alta.

- [ ] **Step 1: Test del service (falla)** — fake repo + casos: alta sin `codigo_interno` → error; alta con `sexo` inválido → error; alta válida asigna `estado=activo`; `ErrConflict` del repo se propaga.

```go
package ejemplares

import (
	"context"
	"errors"
	"testing"

	"sgg-backend/internal/httpx"
)

type fakeRepo struct {
	created Ejemplar
	err     error
}

func (f *fakeRepo) Create(_ context.Context, e Ejemplar) (Ejemplar, error) {
	if f.err != nil {
		return Ejemplar{}, f.err
	}
	e.ID = "00000000-0000-0000-0000-000000000001"
	f.created = e
	return e, nil
}
func (f *fakeRepo) Update(_ context.Context, e Ejemplar) (Ejemplar, error) { return e, f.err }
func (f *fakeRepo) GetByID(_ context.Context, id string) (Ejemplar, error) {
	return Ejemplar{ID: id}, f.err
}
func (f *fakeRepo) List(context.Context, Filtro, httpx.Page) ([]Ejemplar, int, error) {
	return nil, 0, f.err
}

func TestCrearValidaciones(t *testing.T) {
	svc := NewService(&fakeRepo{})
	if _, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "", EspecieID: 1, Sexo: "hembra"}); err == nil {
		t.Fatal("esperaba error por codigo_interno vacío")
	}
	if _, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "x"}); err == nil {
		t.Fatal("esperaba error por sexo inválido")
	}
	e, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra"})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.Estado != "activo" || e.ID == "" {
		t.Fatalf("alta inválida: %+v", e)
	}
}

func TestCrearConflicto(t *testing.T) {
	svc := NewService(&fakeRepo{err: ErrConflict})
	_, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}
```

- [ ] **Step 2: Verificar que falla** — `go test ./internal/ejemplares/...` → FAIL.

- [ ] **Step 3: Implementar `models.go`, `repo.go`, `service.go`**

`models.go` — struct `Ejemplar` con tags JSON (snake_case), punteros para nullable; `Filtro{EspecieID *int16; DuenoID *int32; Estado *string; EstadoReproductivo *string; EstablecimientoID *int32; ConDiio *bool; Buscar string}`.

`repo.go` — interface `Repo` + `var ErrNotFound, ErrConflict, errValidacion`.

`service.go`:

```go
package ejemplares

import (
	"context"
	"fmt"
	"strings"
)

type Service struct{ repo Repo }

func NewService(r Repo) *Service { return &Service{repo: r} }

var sexosValidos = map[string]bool{"hembra": true, "macho": true}
var estadosValidos = map[string]bool{"activo": true, "vendido": true, "muerto": true}

func (s *Service) validar(e Ejemplar, esAlta bool) error {
	if strings.TrimSpace(e.CodigoInterno) == "" {
		return fmt.Errorf("%w: el código interno es obligatorio", errValidacion)
	}
	if e.EspecieID <= 0 {
		return fmt.Errorf("%w: la especie es obligatoria", errValidacion)
	}
	if !sexosValidos[e.Sexo] {
		return fmt.Errorf("%w: sexo inválido (hembra|macho)", errValidacion)
	}
	if !esAlta && !estadosValidos[e.Estado] {
		return fmt.Errorf("%w: estado inválido", errValidacion)
	}
	return nil
}

func (s *Service) Crear(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	if e.Estado == "" {
		e.Estado = "activo"
	}
	if err := s.validar(e, true); err != nil {
		return Ejemplar{}, err
	}
	return s.repo.Create(ctx, e)
}

func (s *Service) Actualizar(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	if err := s.validar(e, false); err != nil {
		return Ejemplar{}, err
	}
	return s.repo.Update(ctx, e)
}

func (s *Service) Obtener(ctx context.Context, id string) (Ejemplar, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Listar(ctx context.Context, f Filtro, p httpx.Page) ([]Ejemplar, int, error) {
	return s.repo.List(ctx, f, p)
}
```

(Agrega el import `"sgg-backend/internal/httpx"`.)

- [ ] **Step 4: Verificar que pasa** — `go test ./internal/ejemplares/...` → PASS.

- [ ] **Step 5: Implementar `repo_pg.go`** — INSERT/UPDATE/SELECT sobre `sgg.ejemplar`. `Create` usa `RETURNING id, creado_en, actualizado_en`; `isUnique`→`ErrConflict`. `GetByID` → `ErrNotFound` en `pgx.ErrNoRows`. `List` construye WHERE dinámico según `Filtro` (incl. `Buscar` con `ILIKE` sobre `codigo_interno` y, vía subconsulta/JOIN a `ejemplar_diio` vigente, sobre `diio_completo`; `ConDiio` filtra existencia de DIIO vigente) y devuelve `(items, total, err)` con `COUNT(*) OVER()` o un `COUNT` separado. `Update` con `actualizado_en = now()` y `RowsAffected()==0`→`ErrNotFound`.

- [ ] **Step 6: Verificar** — `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 7: Commit**

```bash
git add apps/backend/internal/ejemplares
git commit -m "feat(ejemplares): modelo, repo pgx y service (alta/edición/ficha) con validaciones"
```

---

### Task 7: Ejemplar — handlers, listado faceteado y montaje de rutas

**Files:**
- Create: `apps/backend/internal/ejemplares/handlers.go`
- Create: `apps/backend/internal/ejemplares/routes.go`
- Modify: `apps/backend/internal/httpserver/server.go`

**Interfaces:**
- Consumes: `ejemplares.Service`, `httpx.*`.
- Produces: rutas montadas por `ejemplares.Register(rg, ejemplares.Deps{Pool})`:
  - `GET /ejemplares` — filtros query: `especie_id`, `dueno_id`, `estado`, `estado_reproductivo`, `establecimiento_id`, `con_diio` (true/false), `buscar`; paginado (`httpx.ParsePage`); respuesta `httpx.Collection`.
  - `GET /ejemplares/:id` — ficha (por ahora el ejemplar; SAG/DIIO/genealogía se agregan en Tasks 8-10 al ensamblar la ficha).
  - `POST /ejemplares`, `PUT /ejemplares/:id`.

- [ ] **Step 1: Implementar `handlers.go`** — parsea filtros a `Filtro` (punteros solo si el query param está presente y es válido), llama al service, mapea errores con un `failFromErr` local (mismo patrón de catálogos: `ErrNotFound`→404 `no_encontrado`, `ErrConflict`→409 `conflicto`, validación→400 `validacion`, resto→500 `interno`). `create`/`update` bindean JSON; `update` fija `e.ID` desde el path.

- [ ] **Step 2: Implementar `routes.go`** — `Deps{Pool}`, `Register(rg, deps)` crea `NewPgRepo(pool)` y `NewService(repo)`, monta las 4 rutas.

- [ ] **Step 3: Montar en `server.go`** — `ejemplares.Register(api, ejemplares.Deps{Pool: pool})`.

- [ ] **Step 4: Verificar** — `cd apps/backend && gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/backend/internal/ejemplares apps/backend/internal/httpserver/server.go
git commit -m "feat(ejemplares): handlers + listado faceteado + rutas /api/v1/ejemplares"
```

---

### Task 8: Ejemplar SAG (bloque 1:1 en la ficha)

**Files:**
- Modify: `apps/backend/internal/ejemplares/models.go` (struct `EjemplarSag`, campo `Sag *EjemplarSag` en la ficha)
- Modify: `apps/backend/internal/ejemplares/repo.go`, `apps/backend/internal/ejemplares/repo_pg.go` (upsert + get de SAG)
- Modify: `apps/backend/internal/ejemplares/service.go`, `apps/backend/internal/ejemplares/service_test.go`
- Modify: `apps/backend/internal/ejemplares/handlers.go`, `apps/backend/internal/ejemplares/routes.go`

**Interfaces:**
- Produces: `EjemplarSag{PABCO bool; Categoria string; EstablecimientoNacimientoID *int32; HistorialAnabolicos string; ExisteEnSag bool; Notas string}`.
- Produces: repo `GetSag(ctx, ejemplarID string) (*EjemplarSag, error)` (nil si no hay fila) y `UpsertSag(ctx, ejemplarID string, s EjemplarSag) error`.
- Produces: service `ObtenerSag`/`GuardarSag` (valida que el ejemplar exista → `ErrNotFound`).
- Produces: rutas `GET /ejemplares/:id/sag`, `PUT /ejemplares/:id/sag`.

- [ ] **Step 1: Test del service (falla)** — `GuardarSag` sobre un ejemplar inexistente devuelve `ErrNotFound`; sobre uno existente persiste (fake repo). Añade a `service_test.go`.

- [ ] **Step 2: Verificar que falla** — `go test ./internal/ejemplares/... -run Sag` → FAIL.

- [ ] **Step 3: Implementar** modelo, métodos de repo (interface + pgx con `INSERT ... ON CONFLICT (ejemplar_id) DO UPDATE`), service (`GuardarSag` primero hace `GetByID` para validar existencia), handlers y rutas.

- [ ] **Step 4: Verificar que pasa** — `go test ./internal/ejemplares/... -run Sag` → PASS.

- [ ] **Step 5: Verificar todo** — `gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 6: Commit**

```bash
git add apps/backend/internal/ejemplares
git commit -m "feat(ejemplares): datos SAG 1:1 (GET/PUT /ejemplares/:id/sag)"
```

---

### Task 9: DIIO — historial, asignación y cambio de arete (transaccional)

**Files:**
- Modify: `apps/backend/internal/ejemplares/models.go` (`Diio`)
- Modify: `apps/backend/internal/ejemplares/repo.go`, `apps/backend/internal/ejemplares/repo_pg.go`
- Create: `apps/backend/internal/ejemplares/diio_service.go`, `apps/backend/internal/ejemplares/diio_service_test.go`
- Modify: `apps/backend/internal/ejemplares/handlers.go`, `apps/backend/internal/ejemplares/routes.go`

**Interfaces:**
- Produces: `Diio{ID int64; DiioCompleto string; DiioSag, DiioFormateado string; FechaAsignacion time.Time; FechaBaja *time.Time; Motivo, Observaciones string}`.
- Produces: repo `ListDiio(ctx, ejemplarID string) ([]Diio, error)`, `Asignar(ctx, ejemplarID string, d Diio) (Diio, error)` (INSERT vigente; `ErrConflict` si ya hay vigente o DIIO duplicado), `Cambiar(ctx, ejemplarID string, nuevo Diio) (Diio, error)` — en **una transacción**: `UPDATE ... SET fecha_baja=current_date WHERE ejemplar_id=$1 AND fecha_baja IS NULL` y luego INSERT del nuevo vigente.
- Produces: `DiioService` con `Historial`, `Asignar` (motivo por defecto `asignacion`), `Cambiar` (motivo obligatorio ∈ {caida_arete, reemplazo, correccion_sag}); valida `diio_completo` no vacío y existencia del ejemplar.
- Produces: rutas `GET /ejemplares/:id/diios`, `POST /ejemplares/:id/diios/asignar`, `POST /ejemplares/:id/diios/cambiar`.

- [ ] **Step 1: Test del service (falla)** — con un fake repo que registra llamadas: `Asignar` valida `diio_completo` no vacío; `Cambiar` exige motivo válido (rechaza `asignacion` y vacío); ambos propagan `ErrNotFound` si el ejemplar no existe y `ErrConflict` del repo.

```go
package ejemplares

import (
	"context"
	"testing"
)

type fakeDiioRepo struct {
	ejExiste bool
	cambios  int
}

func (f *fakeDiioRepo) GetByID(_ context.Context, id string) (Ejemplar, error) {
	if !f.ejExiste {
		return Ejemplar{}, ErrNotFound
	}
	return Ejemplar{ID: id}, nil
}
func (f *fakeDiioRepo) ListDiio(context.Context, string) ([]Diio, error) { return nil, nil }
func (f *fakeDiioRepo) Asignar(_ context.Context, _ string, d Diio) (Diio, error) { return d, nil }
func (f *fakeDiioRepo) Cambiar(_ context.Context, _ string, d Diio) (Diio, error) {
	f.cambios++
	return d, nil
}

func TestDiioCambiarMotivo(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: "asignacion"}); err == nil {
		t.Fatal("esperaba rechazo de motivo 'asignacion' en cambio")
	}
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: "reemplazo"}); err != nil {
		t.Fatalf("cambio válido rechazado: %v", err)
	}
}

func TestDiioAsignarEjemplarInexistente(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: false})
	if _, err := svc.Asignar(context.Background(), "nope", Diio{DiioCompleto: "X"}); err == nil {
		t.Fatal("esperaba ErrNotFound por ejemplar inexistente")
	}
}
```

> Nota: el `DiioService` depende de una interfaz acotada (p. ej. `DiioRepo` con `GetByID/ListDiio/Asignar/Cambiar`) para poder testear con el fake. `PgRepo` la implementa.

- [ ] **Step 2: Verificar que falla** — `go test ./internal/ejemplares/... -run Diio` → FAIL.

- [ ] **Step 3: Implementar** `diio_service.go` (con la interfaz `DiioRepo`), los métodos pgx (`ListDiio`, `Asignar`, `Cambiar` con `r.pool.Begin(ctx)` → update-vigente + insert → commit/rollback; `isUnique`→`ErrConflict`), handlers y rutas.

- [ ] **Step 4: Verificar que pasa** — `go test ./internal/ejemplares/... -run Diio` → PASS.

- [ ] **Step 5: Verificar todo** — `gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 6: Commit**

```bash
git add apps/backend/internal/ejemplares
git commit -m "feat(ejemplares): historial de DIIO + asignación y cambio de arete transaccional"
```

---

### Task 10: Genealogía (árbol ascendente) + ensamblado de la ficha

**Files:**
- Modify: `apps/backend/internal/ejemplares/models.go` (`GenealogiaNodo`, `Ficha`)
- Create: `apps/backend/internal/ejemplares/genealogia_service.go`, `apps/backend/internal/ejemplares/genealogia_service_test.go`
- Modify: `apps/backend/internal/ejemplares/handlers.go`, `apps/backend/internal/ejemplares/routes.go`, `apps/backend/internal/ejemplares/service.go`

**Interfaces:**
- Produces: `GenealogiaNodo{ID, CodigoInterno string; Madre, Padre *GenealogiaNodo}`.
- Produces: `GenealogiaService.Ascendencia(ctx, id string, niveles int) (*GenealogiaNodo, error)` — recorre `madre_id`/`padre_id` hasta `niveles` (default 3, máx 6), corta ciclos con un set de visitados; usa un `padresRepo` con `padres(ctx, id) (madreID, padreID *string, codigo string, error)`.
- Produces: `Ficha{Ejemplar; Sag *EjemplarSag; DiioVigente *Diio; Diios []Diio}` devuelta por `GET /ejemplares/:id` (ensamblada por el service a partir de las piezas de Tasks 6, 8, 9).
- Produces: ruta `GET /ejemplares/:id/genealogia?niveles=`.

- [ ] **Step 1: Test del service (falla)** — fake `padresRepo` con un árbol pequeño (abuela→madre→cría), verifica que `Ascendencia("cria", 2)` arma madre y abuela y respeta el corte de niveles; y que un ciclo (a→b→a) no cuelga (corta por visitados).

- [ ] **Step 2: Verificar que falla** — `go test ./internal/ejemplares/... -run Genealogia` → FAIL.

- [ ] **Step 3: Implementar** `genealogia_service.go` (recursión con límite de niveles + set de visitados por ID), el método pgx `padres`, el ensamblado de `Ficha` en `service.go` (`Obtener` ahora devuelve `Ficha`: ejemplar + `GetSag` + `ListDiio` + marca el vigente donde `FechaBaja==nil`), y actualiza el handler `get` para responder la ficha completa. Agrega la ruta de genealogía.

- [ ] **Step 4: Verificar que pasa** — `go test ./internal/ejemplares/... -run Genealogia` → PASS.

- [ ] **Step 5: Verificar todo** — `gofmt -w ./... && go test ./... && go vet ./...` → PASS.

- [ ] **Step 6: Commit**

```bash
git add apps/backend/internal/ejemplares
git commit -m "feat(ejemplares): genealogía ascendente + ficha completa (SAG + DIIO) en GET /ejemplares/:id"
```

---

### Task 11: Integración end-to-end + documentación

**Files:**
- Modify: `docs/ARCHITECTURE.md` (endpoints P1), `CHANGELOG.md`
- (No código nuevo; valida el stack real.)

**Interfaces:**
- Consumes: todo P1 + el stack de P0 (`make up`).
- Produces: evidencia de que la migración P1 se aplica y las rutas responden a través de nginx con token.

- [ ] **Step 1: Levantar el stack y aplicar migraciones**

```bash
make up
docker compose --env-file .env -f docker-compose.yml -f docker-compose.dev.yml logs migrate | grep 202607170002
```
Expected: la migración `202607170002__dominio_p1.sql` aparece aplicada.

- [ ] **Step 2: Smoke CRUD de catálogos (a través de nginx, token inyectado)**

```bash
BASE=http://localhost:8090/api/v1
curl -s -X POST $BASE/especies -H 'Content-Type: application/json' \
  -d '{"codigo":"bovino","nombre":"Bovino","usa_genetica":true,"usa_ia":true,"usa_diio":true}'
curl -s $BASE/especies
curl -s -X POST $BASE/duenos -H 'Content-Type: application/json' -d '{"nombre":"Arturo"}'
```
Expected: 201 con el recurso creado; el listado incluye "Bovino".

- [ ] **Step 3: Smoke de ejemplar + DIIO + ficha**

```bash
# crea un ejemplar (usa el id de especie devuelto arriba, p.ej. 1)
EJ=$(curl -s -X POST $BASE/ejemplares -H 'Content-Type: application/json' \
  -d '{"codigo_interno":"V-001","especie_id":1,"sexo":"hembra"}')
echo "$EJ"
ID=$(echo "$EJ" | tr -d ' ' | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
# asigna DIIO
curl -s -X POST $BASE/ejemplares/$ID/diios/asignar -H 'Content-Type: application/json' \
  -d '{"diio_completo":"152000015054756","motivo":"asignacion"}'
# cambia DIIO (cae el arete)
curl -s -X POST $BASE/ejemplares/$ID/diios/cambiar -H 'Content-Type: application/json' \
  -d '{"diio_completo":"152000027814054","motivo":"caida_arete"}'
# ficha: debe mostrar 2 diios, uno vigente
curl -s $BASE/ejemplares/$ID
# listado faceteado
curl -s "$BASE/ejemplares?especie_id=1&buscar=V-001"
```
Expected: alta 201; asignación y cambio OK; la ficha muestra `diios` con 2 entradas y `diio_vigente` = el segundo; el listado encuentra el ejemplar.

- [ ] **Step 4: Verificar la invariante de un-vigente**

```bash
# intentar asignar un segundo DIIO vigente directamente debe fallar con 409
curl -s -o /dev/null -w "%{http_code}\n" -X POST $BASE/ejemplares/$ID/diios/asignar \
  -H 'Content-Type: application/json' -d '{"diio_completo":"999","motivo":"asignacion"}'
```
Expected: `409` (ya hay un DIIO vigente).

- [ ] **Step 5: Documentar**

Actualiza `docs/ARCHITECTURE.md` con la lista de endpoints P1 (catálogos, ejemplares, sag, diios, genealogía) y el envelope de error. Mueve/añade en `CHANGELOG.md` bajo `[Unreleased]` la entrada P1.

- [ ] **Step 6: Bajar el stack y commit**

```bash
make down
git add docs/ARCHITECTURE.md CHANGELOG.md
git commit -m "docs(p1): endpoints de catálogos y ejemplares + verificación de integración"
```

---

## Self-Review (cobertura del spec por P1)

- **Catálogos (spec §4.1, §5):** especie con flags (Task 3), raza/tipo (Task 4), dueno/establecimiento/producto (Task 5). ✓
- **Ejemplar unificado + identidad (spec §4.2):** uuid + codigo_interno, campos comunes, punteros nullable, FK a catálogos y auto-referencia madre/padre (Tasks 2, 6, 7). ✓
- **DIIO como historial, no llave natural + cambio de arete transaccional (spec §4.2):** Task 9 + índices parciales de Task 2. ✓
- **SAG en la ficha (spec §4.2):** Task 8. Exportación SAG → P5 (fuera de P1). ✓
- **Genealogía (spec §4.2):** Task 10 (padre/madre ejemplar). Vínculo a toro de semen → P2. ✓
- **Listado faceteado + búsqueda (spec §5):** Task 7. ✓
- **Seguridad/token, envelope, paginación, español:** Task 1 + convención transversal. ✓
- **Fuera de P1 (por fases):** frontend de ejemplares (P1-frontend), semen/termos (P2), reproducción (P3), sanidad/movimientos (P4), reportes/export (P5), seed (P6).

**Placeholder scan:** no hay "TBD/TODO". Tres tareas (4, 5) indican "implementa los get/create/update siguiendo la forma mostrada para especie" con el patrón ya escrito por completo en Task 3 y las firmas y cuerpos representativos incluidos — es aplicación mecánica del mismo patrón concreto, no un placeholder de diseño.

**Type consistency:** `httpx.Page`, `ErrNotFound/ErrConflict/errValidacion` por paquete, `PgRepo` con métodos sufijados por entidad para evitar colisiones de interfaz, `Ejemplar`/`Ficha`/`Diio`/`EjemplarSag`/`GenealogiaNodo`, y firmas `Service`/`Register(rg, Deps{Pool})` usadas consistentemente entre tareas. ✓
```
