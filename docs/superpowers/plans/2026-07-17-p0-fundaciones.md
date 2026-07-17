# SGG P0 · Fundaciones — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Levantar el esqueleto dockerizado de SGG — API Gin protegida por token con `/health`, runner de migraciones auto-aplicado, Postgres persistente, nginx que sirve la SPA Angular con el tema azul-carbón y nav rail, y un deployer poller — de modo que `make up` deje la app corriendo (vacía pero funcional).

**Architecture:** Monorepo autocontenido con front y back separados, orquestado por Docker Compose con overlays dev/prd seleccionados por `SGG_ENV`. Backend Go/Gin en capas; migraciones aplicadas por un servicio one-shot `migrate` del que `backend` depende. nginx es el único servicio con puerto público e inyecta el token hacia el backend. Deployer en Go hace polling de `main` en GitHub.

**Tech Stack:** Go 1.22+, Gin, pgx/v5, Postgres 16, Angular 22, Tailwind 4, nginx, Docker Compose, Make.

## Global Constraints

- **Independencia total:** SGG no integra con ningún servicio/base externo (sin Keycloak/psc/CDM). Postgres, token y deployer propios.
- **Go:** 1.22+, framework **Gin**, capas `handlers → services → repositories`, acceso a Postgres con `pgx/v5`. Nunca `go build ./...` que deje binarios en el árbol; usar `go test`/`go vet`/`go run`.
- **Frontend:** Angular 22 + Tailwind 4. **Modo oscuro permanente**, base azul-carbón (fondo `#0a0f1a`, superficie `#0d1526`/`#101a30`, borde `#1e2c49`), primario teal `#3aa6c9`, acento ocre `#d9a24a` (solo alertas), texto `#e3e9f2` / secundario `#7e8ea8`.
- **Idioma:** toda prosa visible al usuario en español neutro (tuteo estándar, sin voseo). Código e identificadores en inglés.
- **Seguridad:** todas las rutas `/api/v1/*` exigen header `X-API-Token` == `SGG_API_TOKEN`; `/health` abierto. Sin login de usuarios.
- **Migraciones:** forward-only, orden lexicográfico, self-registro en `meta.migracion`. Nombre `YYYYMMDDNNNN__descripcion.sql`.
- **Overlay:** `SGG_ENV` ∈ {`dev`,`prd`}. Solo `nginx` publica puertos al host.
- **Git:** `dev` = rama de trabajo, `main` = producción (fast-forward). Commits con `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.

---

## File Structure

```
sgg/
├── apps/
│   ├── backend/
│   │   ├── go.mod, go.sum
│   │   ├── cmd/
│   │   │   ├── server/main.go          arranque API
│   │   │   └── migrate/main.go         runner one-shot
│   │   ├── internal/
│   │   │   ├── config/config.go        carga de env
│   │   │   ├── httpserver/server.go    router Gin + rutas
│   │   │   ├── httpserver/health.go    handler /health
│   │   │   ├── middleware/token.go     middleware X-API-Token
│   │   │   ├── db/pool.go              pool pgx
│   │   │   └── migrate/runner.go       lógica de migraciones
│   │   ├── Dockerfile                  build prd (server)
│   │   ├── Dockerfile.migrate          build prd (migrate)
│   │   └── Dockerfile.dev              hot-reload (air)
│   ├── frontend/                        Angular 22 + Tailwind 4
│   │   ├── src/app/... (shell, nav rail, rutas placeholder)
│   │   ├── src/styles.css               tema oscuro azul-carbón
│   │   ├── Dockerfile / Dockerfile.dev
│   │   └── nginx no aquí (ver infra/)
├── database/
│   └── migrations/
│       └── 202607170001__init_meta.sql
├── deployer/
│   ├── go.mod
│   ├── main.go
│   └── Dockerfile
├── infra/
│   └── nginx/
│       ├── nginx.conf
│       └── Dockerfile
├── base/                                (Excel — ya existe, no versionado en P0)
├── docs/
├── docker-compose.yml
├── docker-compose.dev.yml
├── docker-compose.prd.yml
├── Makefile
├── .env.example
├── .env                                 (gitignored)
├── CLAUDE.md
├── CHANGELOG.md
└── README.md
```

---

## Preludio: rama de trabajo

- [ ] **Step 0: Crear y usar la rama `dev`**

```bash
cd /c/Users/cazocar/Proyectos/sgg
git checkout -b dev
```

Todo P0 se commitea en `dev`.

---

### Task 1: Documentación y esqueleto de repo

**Files:**
- Create: `README.md`, `CLAUDE.md`, `CHANGELOG.md`, `.env.example`
- Create: `docs/ARCHITECTURE.md`, `docs/AUTH.md`

**Interfaces:**
- Produces: variables de entorno canónicas (nombres) que consumen todas las tareas: `SGG_ENV`, `SGG_API_TOKEN`, `SGG_DB_HOST`, `SGG_DB_PORT`, `SGG_DB_NAME`, `SGG_DB_USER`, `SGG_DB_PASSWORD`, `SGG_BACKEND_PORT`, `SGG_HTTP_PORT`, `DEPLOYER_REPO_URL`, `DEPLOYER_BRANCH`, `DEPLOYER_INTERVAL_SECONDS`, `DEPLOYER_WORKDIR`, `DEPLOYER_GITHUB_TOKEN`.

- [ ] **Step 1: Crear `.env.example`**

```dotenv
# Entorno: dev | prd
SGG_ENV=dev

# Seguridad: token de API (cámbialo en prd)
SGG_API_TOKEN=dev-token-cambiar

# Postgres
SGG_DB_HOST=db
SGG_DB_PORT=5432
SGG_DB_NAME=sgg
SGG_DB_USER=sgg_app
SGG_DB_PASSWORD=dev-db-pass-cambiar

# Backend
SGG_BACKEND_PORT=8080

# Puerto público (nginx)
SGG_HTTP_PORT=8090

# Deployer (solo prd)
DEPLOYER_REPO_URL=https://github.com/cazocarma/sgg.git
DEPLOYER_BRANCH=main
DEPLOYER_INTERVAL_SECONDS=300
DEPLOYER_WORKDIR=/opt/sgg
DEPLOYER_GITHUB_TOKEN=
```

- [ ] **Step 2: Crear `README.md`** con arranque:

```markdown
# SGG — Sistema de Gestión Ganadera

Gestión integral de un criadero multi-especie (bovino con genética/IA, ovino).
Proyecto autónomo: Go/Gin + Angular 22 + Postgres, dockerizado.

## Arranque (dev)

    make setup-env      # copia .env.example -> .env
    # edita .env si hace falta
    make up             # levanta db + migrate + backend + frontend + nginx
    # abre http://localhost:8090

## Comandos

    make help
    make doctor         # valida .env y overlay
    make up / down / ps / logs
    make db-migrate     # aplica migraciones a mano
    make down-v         # baja y borra volúmenes (¡destruye datos!)

## Ramas

- `dev`  — trabajo
- `main` — producción (deploy por poller, fast-forward)
```

- [ ] **Step 3: Crear `CLAUDE.md`** (estándar del repo):

```markdown
# CLAUDE.md — SGG

Proyecto autónomo. NO integrar con psc/Keycloak/CDM ni bases externas.

## Layout
Monorepo: apps/backend (Go/Gin), apps/frontend (Angular 22 + Tailwind 4),
database/migrations, deployer/, infra/nginx. Overlay por SGG_ENV (dev/prd).

## Comandos
make up|down|ps|logs|doctor|db-migrate|seed. Backend: go test ./... (nunca go build ./...).
Frontend: npm start / npm run build / npm run lint.

## Convenciones
- Capas backend: handlers -> services -> repositories. Lógica solo en services. pgx/v5.
- Migraciones forward-only, orden lexicográfico, self-registro en meta.migracion.
- Seguridad: X-API-Token en /api/v1/*; /health abierto. Sin login.
- UI: modo oscuro permanente azul-carbón (ver docs/ARCHITECTURE.md), español neutro.
- SOLID, sin workarounds, sin código legado; borrar lo que quede sin uso.
```

- [ ] **Step 4: Crear `CHANGELOG.md`** (Keep a Changelog):

```markdown
# Changelog

Formato: Keep a Changelog. Fechas DD-MM-YYYY.

## [Unreleased]
### Added
- P0 Fundaciones: esqueleto dockerizado (Gin + token + /health), runner de
  migraciones, Postgres, nginx + SPA Angular con tema oscuro azul-carbón, deployer poller.
```

- [ ] **Step 5: Crear `docs/ARCHITECTURE.md` y `docs/AUTH.md`**

`docs/ARCHITECTURE.md` — copia las secciones 3, 6 y 7 del spec (`docs/superpowers/specs/2026-07-17-sgg-design.md`), incluyendo la paleta exacta de la sección Global Constraints de este plan.

`docs/AUTH.md`:

```markdown
# AUTH — SGG

Sin login de usuarios. Acceso por red privada + token de API.

- Backend exige header `X-API-Token` == `SGG_API_TOKEN` en todas las rutas `/api/v1/*`.
- `/health` es público.
- La SPA se sirve por nginx; nginx inyecta `X-API-Token` en el proxy hacia el backend,
  así el navegador no maneja el secreto. Integraciones directas usan el mismo header.
- Token distinto por entorno (.env dev vs prd). .env es gitignored (chmod 600).
```

- [ ] **Step 6: Commit**

```bash
git add README.md CLAUDE.md CHANGELOG.md .env.example docs/ARCHITECTURE.md docs/AUTH.md
git commit -m "docs: esqueleto de repo y documentación base (P0)"
```

---

### Task 2: Backend — módulo Go y cargador de configuración

**Files:**
- Create: `apps/backend/go.mod`
- Create: `apps/backend/internal/config/config.go`
- Test: `apps/backend/internal/config/config_test.go`

**Interfaces:**
- Produces: `config.Config` struct con campos `Env string`, `APIToken string`, `BackendPort string`, `DB config.DB` (`Host,Port,Name,User,Password string`); función `config.Load() (Config, error)` que lee de variables de entorno y falla si falta `SGG_API_TOKEN` o cualquier `SGG_DB_*`.
- Produces: `func (c Config) DSN() string` → cadena de conexión pgx.

- [ ] **Step 1: Inicializar el módulo Go**

Run:
```bash
cd apps/backend && go mod init sgg-backend && go get github.com/gin-gonic/gin@latest github.com/jackc/pgx/v5@latest
```
Expected: se crean `go.mod` y `go.sum` con Gin y pgx.

- [ ] **Step 2: Escribir el test que falla**

Create `apps/backend/internal/config/config_test.go`:

```go
package config

import "testing"

func setEnv(t *testing.T) {
	t.Setenv("SGG_ENV", "dev")
	t.Setenv("SGG_API_TOKEN", "tok")
	t.Setenv("SGG_BACKEND_PORT", "8080")
	t.Setenv("SGG_DB_HOST", "db")
	t.Setenv("SGG_DB_PORT", "5432")
	t.Setenv("SGG_DB_NAME", "sgg")
	t.Setenv("SGG_DB_USER", "sgg_app")
	t.Setenv("SGG_DB_PASSWORD", "p")
}

func TestLoadOK(t *testing.T) {
	setEnv(t)
	c, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.APIToken != "tok" || c.DB.Host != "db" || c.BackendPort != "8080" {
		t.Fatalf("unexpected config: %+v", c)
	}
	want := "postgres://sgg_app:p@db:5432/sgg?sslmode=disable"
	if c.DSN() != want {
		t.Fatalf("DSN got %q want %q", c.DSN(), want)
	}
}

func TestLoadMissingToken(t *testing.T) {
	setEnv(t)
	t.Setenv("SGG_API_TOKEN", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when SGG_API_TOKEN is empty")
	}
}
```

- [ ] **Step 3: Verificar que falla**

Run: `cd apps/backend && go test ./internal/config/...`
Expected: FAIL (paquete/símbolos no existen).

- [ ] **Step 4: Implementar `config.go`**

Create `apps/backend/internal/config/config.go`:

```go
package config

import (
	"fmt"
	"os"
)

type DB struct {
	Host, Port, Name, User, Password string
}

type Config struct {
	Env         string
	APIToken    string
	BackendPort string
	DB          DB
}

func (c Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DB.User, c.DB.Password, c.DB.Host, c.DB.Port, c.DB.Name)
}

func req(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("falta variable de entorno %s", key)
	}
	return v, nil
}

func Load() (Config, error) {
	var c Config
	var err error
	c.Env = os.Getenv("SGG_ENV")
	if c.Env == "" {
		c.Env = "dev"
	}
	if c.APIToken, err = req("SGG_API_TOKEN"); err != nil {
		return c, err
	}
	c.BackendPort = os.Getenv("SGG_BACKEND_PORT")
	if c.BackendPort == "" {
		c.BackendPort = "8080"
	}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{"SGG_DB_HOST", &c.DB.Host},
		{"SGG_DB_PORT", &c.DB.Port},
		{"SGG_DB_NAME", &c.DB.Name},
		{"SGG_DB_USER", &c.DB.User},
		{"SGG_DB_PASSWORD", &c.DB.Password},
	} {
		if *f.dst, err = req(f.key); err != nil {
			return c, err
		}
	}
	return c, nil
}
```

- [ ] **Step 5: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/config/...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add apps/backend/go.mod apps/backend/go.sum apps/backend/internal/config/
git commit -m "feat(backend): módulo Go y cargador de configuración por env"
```

---

### Task 3: Backend — servidor Gin y `/health`

**Files:**
- Create: `apps/backend/internal/httpserver/server.go`
- Create: `apps/backend/internal/httpserver/health.go`
- Test: `apps/backend/internal/httpserver/health_test.go`

**Interfaces:**
- Consumes: `config.Config`.
- Produces: `func httpserver.New(cfg config.Config) *gin.Engine` que registra `GET /health` (público) y un grupo `/api/v1` (rutas se agregan en tareas futuras). `/health` responde `200` con JSON `{"status":"ok"}`.

- [ ] **Step 1: Escribir el test que falla**

Create `apps/backend/internal/httpserver/health_test.go`:

```go
package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sgg-backend/internal/config"
)

func TestHealthOK(t *testing.T) {
	gin := New(config.Config{APIToken: "tok"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	gin.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want 200", w.Code)
	}
	var body map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["status"] != "ok" {
		t.Fatalf("body got %v", body)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/httpserver/...`
Expected: FAIL (`New` indefinido).

- [ ] **Step 3: Implementar `health.go` y `server.go`**

Create `apps/backend/internal/httpserver/health.go`:

```go
package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
```

Create `apps/backend/internal/httpserver/server.go`:

```go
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
```

- [ ] **Step 4: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/httpserver/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/backend/internal/httpserver/
git commit -m "feat(backend): servidor Gin con endpoint /health"
```

---

### Task 4: Backend — middleware de token en `/api/v1`

**Files:**
- Create: `apps/backend/internal/middleware/token.go`
- Test: `apps/backend/internal/middleware/token_test.go`
- Modify: `apps/backend/internal/httpserver/server.go`

**Interfaces:**
- Produces: `func middleware.RequireToken(token string) gin.HandlerFunc` — 401 JSON `{"error":"token inválido o ausente"}` si el header `X-API-Token` no coincide; continúa si coincide.
- Modifies: el grupo `/api/v1` usa `RequireToken(cfg.APIToken)` y expone una ruta de prueba `GET /api/v1/ping` → `{"pong":true}` para validar el gate.

- [ ] **Step 1: Escribir el test que falla**

Create `apps/backend/internal/middleware/token_test.go`:

```go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api/v1", RequireToken("secret"))
	g.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"pong": true}) })
	return r
}

func TestTokenMissing(t *testing.T) {
	w := httptest.NewRecorder()
	newRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d want 401", w.Code)
	}
}

func TestTokenWrong(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	req.Header.Set("X-API-Token", "nope")
	newRouter().ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d want 401", w.Code)
	}
}

func TestTokenOK(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	req.Header.Set("X-API-Token", "secret")
	newRouter().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want 200", w.Code)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/middleware/...`
Expected: FAIL (`RequireToken` indefinido).

- [ ] **Step 3: Implementar `token.go`**

Create `apps/backend/internal/middleware/token.go`:

```go
package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireToken exige que el header X-API-Token coincida con token.
func RequireToken(token string) gin.HandlerFunc {
	want := []byte(token)
	return func(c *gin.Context) {
		got := []byte(c.GetHeader("X-API-Token"))
		if len(got) == 0 || subtle.ConstantTimeCompare(got, want) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o ausente"})
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 4: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/middleware/...`
Expected: PASS.

- [ ] **Step 5: Cablear el middleware en `server.go`**

Modify `apps/backend/internal/httpserver/server.go` — reemplaza el bloque del grupo `api`:

```go
	"net/http"
	// ...
	"sgg-backend/internal/middleware"
```

```go
	api := r.Group("/api/v1", middleware.RequireToken(cfg.APIToken))
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"pong": true})
	})
```

(Elimina el `_ = api` / `_ = cfg` que quedaron sin uso.)

- [ ] **Step 6: Actualizar el test del server para el gate**

Add a `apps/backend/internal/httpserver/health_test.go`:

```go
func TestPingRequiresToken(t *testing.T) {
	gin := New(config.Config{APIToken: "tok"})
	w := httptest.NewRecorder()
	gin.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("ping sin token got %d want 401", w.Code)
	}
}
```

- [ ] **Step 7: Verificar que todo pasa**

Run: `cd apps/backend && go test ./... && go vet ./...`
Expected: PASS, sin warnings de vet.

- [ ] **Step 8: Commit**

```bash
git add apps/backend/internal/
git commit -m "feat(backend): middleware X-API-Token en /api/v1 + ruta ping"
```

---

### Task 5: Backend — runner de migraciones (lógica pura) + primera migración

**Files:**
- Create: `apps/backend/internal/migrate/runner.go`
- Test: `apps/backend/internal/migrate/runner_test.go`
- Create: `database/migrations/202607170001__init_meta.sql`

**Interfaces:**
- Produces: `type Migration struct { Name string; SQL string }`.
- Produces: `func migrate.Pending(all []Migration, applied []string) []Migration` — devuelve, en orden lexicográfico por `Name`, las migraciones cuyo `Name` no está en `applied`.
- Produces: `func migrate.LoadDir(fsys fs.FS) ([]Migration, error)` — lee archivos `*.sql` de un `fs.FS`, ordenados por nombre.
- Produces (Task 6): `func migrate.Apply(ctx, pool, migrations) error`.

- [ ] **Step 1: Escribir el test que falla**

Create `apps/backend/internal/migrate/runner_test.go`:

```go
package migrate

import (
	"testing"
	"testing/fstest"
)

func TestPendingOrdersAndFilters(t *testing.T) {
	all := []Migration{
		{Name: "202607170002__b.sql"},
		{Name: "202607170001__a.sql"},
		{Name: "202607170003__c.sql"},
	}
	got := Pending(all, []string{"202607170001__a.sql"})
	if len(got) != 2 {
		t.Fatalf("len got %d want 2", len(got))
	}
	if got[0].Name != "202607170002__b.sql" || got[1].Name != "202607170003__c.sql" {
		t.Fatalf("order wrong: %+v", got)
	}
}

func TestLoadDirReadsSQLSorted(t *testing.T) {
	fsys := fstest.MapFS{
		"202607170002__b.sql": {Data: []byte("select 2;")},
		"202607170001__a.sql": {Data: []byte("select 1;")},
		"README.md":            {Data: []byte("ignore")},
	}
	got, err := LoadDir(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "202607170001__a.sql" {
		t.Fatalf("got %+v", got)
	}
	if got[0].SQL != "select 1;" {
		t.Fatalf("sql got %q", got[0].SQL)
	}
}
```

- [ ] **Step 2: Verificar que falla**

Run: `cd apps/backend && go test ./internal/migrate/...`
Expected: FAIL.

- [ ] **Step 3: Implementar la lógica pura en `runner.go`**

Create `apps/backend/internal/migrate/runner.go`:

```go
package migrate

import (
	"io/fs"
	"sort"
	"strings"
)

type Migration struct {
	Name string
	SQL  string
}

// Pending devuelve las migraciones no aplicadas, en orden lexicográfico.
func Pending(all []Migration, applied []string) []Migration {
	done := make(map[string]bool, len(applied))
	for _, a := range applied {
		done[a] = true
	}
	out := make([]Migration, 0, len(all))
	for _, m := range all {
		if !done[m.Name] {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// LoadDir lee los .sql de fsys ordenados por nombre.
func LoadDir(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		data, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, Migration{Name: e.Name(), SQL: string(data)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
```

- [ ] **Step 4: Verificar que pasa**

Run: `cd apps/backend && go test ./internal/migrate/...`
Expected: PASS.

- [ ] **Step 5: Crear la primera migración**

Create `database/migrations/202607170001__init_meta.sql`:

```sql
CREATE SCHEMA IF NOT EXISTS meta;
CREATE SCHEMA IF NOT EXISTS sgg;

CREATE TABLE IF NOT EXISTS meta.migracion (
    nombre       text PRIMARY KEY,
    aplicada_en  timestamptz NOT NULL DEFAULT now()
);
```

- [ ] **Step 6: Commit**

```bash
git add apps/backend/internal/migrate/ database/migrations/202607170001__init_meta.sql
git commit -m "feat(backend): runner de migraciones (lógica) + migración init meta"
```

---

### Task 6: Backend — pool pgx, aplicación de migraciones y binarios `cmd/`

**Files:**
- Create: `apps/backend/internal/db/pool.go`
- Modify: `apps/backend/internal/migrate/runner.go` (agregar `Apply`)
- Create: `apps/backend/cmd/migrate/main.go`
- Create: `apps/backend/cmd/server/main.go`

**Interfaces:**
- Consumes: `config.Config`, `config.DSN()`, `migrate.LoadDir`, `migrate.Pending`.
- Produces: `func db.NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error)`.
- Produces: `func migrate.Apply(ctx context.Context, pool *pgxpool.Pool, migrations []Migration) (applied []string, err error)` — crea `meta.migracion` si falta, lee aplicadas, y aplica cada pendiente dentro de una transacción registrándola.
- Produces: binarios `cmd/server` (arranca la API) y `cmd/migrate` (one-shot).

> Nota: `Apply` se valida por integración al levantar el stack (Task 13). La lógica testeable ya quedó cubierta por `Pending`/`LoadDir` en Task 5.

- [ ] **Step 1: Implementar `db/pool.go`**

Create `apps/backend/internal/db/pool.go`:

```go
package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, dsn)
}
```

- [ ] **Step 2: Agregar `Apply` a `runner.go`**

Add to `apps/backend/internal/migrate/runner.go`:

```go
import (
	// ...añadir:
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Apply crea meta.migracion si falta, y aplica las pendientes en orden.
func Apply(ctx context.Context, pool *pgxpool.Pool, all []Migration) ([]string, error) {
	if _, err := pool.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS meta`); err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS meta.migracion (
		nombre text PRIMARY KEY, aplicada_en timestamptz NOT NULL DEFAULT now())`); err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `SELECT nombre FROM meta.migracion`)
	if err != nil {
		return nil, err
	}
	var applied []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, err
		}
		applied = append(applied, n)
	}
	rows.Close()

	var done []string
	for _, m := range Pending(all, applied) {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return done, err
		}
		if _, err := tx.Exec(ctx, m.SQL); err != nil {
			_ = tx.Rollback(ctx)
			return done, fmt.Errorf("migración %s: %w", m.Name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO meta.migracion (nombre) VALUES ($1)`, m.Name); err != nil {
			_ = tx.Rollback(ctx)
			return done, err
		}
		if err := tx.Commit(ctx); err != nil {
			return done, err
		}
		done = append(done, m.Name)
	}
	return done, nil
}
```

- [ ] **Step 3: Implementar `cmd/migrate/main.go`**

Create `apps/backend/cmd/migrate/main.go`:

```go
package main

import (
	"context"
	"log"
	"os"

	"sgg-backend/internal/config"
	"sgg-backend/internal/db"
	"sgg-backend/internal/migrate"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DSN())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	dir := os.Getenv("SGG_MIGRATIONS_DIR")
	if dir == "" {
		dir = "/migrations"
	}
	all, err := migrate.LoadDir(os.DirFS(dir))
	if err != nil {
		log.Fatalf("cargar migraciones: %v", err)
	}
	done, err := migrate.Apply(ctx, pool, all)
	if err != nil {
		log.Fatalf("aplicar migraciones: %v", err)
	}
	log.Printf("migraciones aplicadas: %d", len(done))
	for _, n := range done {
		log.Printf("  + %s", n)
	}
}
```

- [ ] **Step 4: Implementar `cmd/server/main.go`**

Create `apps/backend/cmd/server/main.go`:

```go
package main

import (
	"context"
	"log"

	"sgg-backend/internal/config"
	"sgg-backend/internal/db"
	"sgg-backend/internal/httpserver"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DSN())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	r := httpserver.New(cfg)
	addr := ":" + cfg.BackendPort
	log.Printf("SGG backend escuchando en %s (env=%s)", addr, cfg.Env)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
```

- [ ] **Step 5: Compilar y testear sin dejar binarios**

Run: `cd apps/backend && go vet ./... && go test ./...`
Expected: PASS. (No usar `go build`; `go vet` valida compilación.)

- [ ] **Step 6: Commit**

```bash
git add apps/backend/internal/db/ apps/backend/internal/migrate/runner.go apps/backend/cmd/
git commit -m "feat(backend): pool pgx, aplicación de migraciones y binarios server/migrate"
```

---

### Task 7: Backend — Dockerfiles (server, migrate, dev)

**Files:**
- Create: `apps/backend/Dockerfile`
- Create: `apps/backend/Dockerfile.migrate`
- Create: `apps/backend/Dockerfile.dev`
- Create: `apps/backend/.air.toml`

**Interfaces:**
- Produces: imágenes `sgg-backend` (server), `sgg-migrate` (one-shot), y build dev con `air` (hot-reload) que monta el código por bind mount.

- [ ] **Step 1: `Dockerfile` (server, multi-stage)**

Create `apps/backend/Dockerfile`:

```dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.20
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/server /server
ENTRYPOINT ["/server"]
```

- [ ] **Step 2: `Dockerfile.migrate`**

Create `apps/backend/Dockerfile.migrate`:

```dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrate

FROM alpine:3.20
COPY --from=build /out/migrate /migrate
ENTRYPOINT ["/migrate"]
```

- [ ] **Step 3: `Dockerfile.dev` + `.air.toml`**

Create `apps/backend/Dockerfile.dev`:

```dockerfile
FROM golang:1.22-alpine
WORKDIR /src
RUN go install github.com/air-verse/air@latest
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENTRYPOINT ["air", "-c", ".air.toml"]
```

Create `apps/backend/.air.toml`:

```toml
root = "."
tmp_dir = "tmp"

[build]
  cmd = "go build -o ./tmp/server ./cmd/server"
  bin = "./tmp/server"
  include_ext = ["go"]
  exclude_dir = ["tmp"]
```

- [ ] **Step 4: Commit**

```bash
git add apps/backend/Dockerfile apps/backend/Dockerfile.migrate apps/backend/Dockerfile.dev apps/backend/.air.toml
git commit -m "build(backend): Dockerfiles server/migrate/dev + air"
```

---

### Task 8: Frontend — scaffold Angular 22 + Tailwind 4 + tema oscuro

**Files:**
- Create: `apps/frontend/` (proyecto Angular)
- Create/Modify: `apps/frontend/src/styles.css`, `apps/frontend/.postcssrc.json`
- Modify: `apps/frontend/src/index.html`

**Interfaces:**
- Produces: app Angular `sgg-frontend` que arranca en `/` con Tailwind 4 activo y el tema oscuro azul-carbón aplicado a `body` (fondo `#0a0f1a`, texto `#e3e9f2`), con variables CSS de la paleta disponibles para toda la UI.

- [ ] **Step 1: Crear el proyecto Angular**

Run (desde `apps/`):
```bash
npx -y @angular/cli@latest new frontend --style=css --routing --ssr=false --skip-git
```
Expected: se crea `apps/frontend` con Angular 22.

- [ ] **Step 2: Instalar Tailwind 4**

Run (desde `apps/frontend`):
```bash
npm install tailwindcss @tailwindcss/postcss postcss
```

Create `apps/frontend/.postcssrc.json`:

```json
{ "plugins": { "@tailwindcss/postcss": {} } }
```

- [ ] **Step 3: Configurar el tema en `styles.css`**

Replace `apps/frontend/src/styles.css`:

```css
@import "tailwindcss";

:root {
  --bg: #0a0f1a;
  --surface: #0d1526;
  --surface-2: #101a30;
  --border: #1e2c49;
  --text: #e3e9f2;
  --text-muted: #7e8ea8;
  --primary: #3aa6c9;
  --primary-strong: #7fd0e6;
  --accent: #d9a24a;
  --accent-strong: #e6c07a;
}

html, body {
  height: 100%;
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}
```

- [ ] **Step 4: Verificar el build**

Run (desde `apps/frontend`): `npm run build`
Expected: build OK (compila con Tailwind).

- [ ] **Step 5: Commit**

```bash
git add apps/frontend
git commit -m "feat(frontend): scaffold Angular 22 + Tailwind 4 + tema oscuro azul-carbón"
```

---

### Task 9: Frontend — shell con nav rail y rutas placeholder

**Files:**
- Create: `apps/frontend/src/app/shell/shell.component.ts` (+ template inline)
- Create: `apps/frontend/src/app/shell/nav-items.ts`
- Modify: `apps/frontend/src/app/app.routes.ts`
- Modify: `apps/frontend/src/app/app.component.ts` / `app.component.html`
- Create: `apps/frontend/src/app/pages/placeholder.component.ts`
- Test: `apps/frontend/src/app/shell/shell.component.spec.ts`

**Interfaces:**
- Consumes: nada del backend todavía (P0 es shell).
- Produces: layout con nav rail lateral colapsable (estado persistido en `localStorage` bajo la clave `sgg.nav.collapsed`), grupos Operación / Genética / Análisis / Configuración, y rutas placeholder que muestran el título de la sección. `NAV_ITEMS` es la fuente única del menú.

- [ ] **Step 1: Escribir el test que falla**

Create `apps/frontend/src/app/shell/shell.component.spec.ts`:

```ts
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ShellComponent } from './shell.component';
import { NAV_ITEMS } from './nav-items';

describe('ShellComponent', () => {
  it('renderiza un enlace por cada item de navegación', async () => {
    await TestBed.configureTestingModule({
      imports: [ShellComponent],
      providers: [provideRouter([])],
    }).compileComponents();
    const fixture = TestBed.createComponent(ShellComponent);
    fixture.detectChanges();
    const links = fixture.nativeElement.querySelectorAll('a[data-nav]');
    const total = NAV_ITEMS.reduce((n, g) => n + g.items.length, 0);
    expect(links.length).toBe(total);
  });
});
```

- [ ] **Step 2: Verificar que falla**

Run (desde `apps/frontend`): `npm test -- --watch=false`
Expected: FAIL (componentes no existen).

- [ ] **Step 3: Crear `nav-items.ts`**

Create `apps/frontend/src/app/shell/nav-items.ts`:

```ts
export interface NavItem { label: string; path: string; icon: string; }
export interface NavGroup { title: string; items: NavItem[]; }

export const NAV_ITEMS: NavGroup[] = [
  { title: 'Operación', items: [
    { label: 'Inicio', path: '/inicio', icon: '🏠' },
    { label: 'Ejemplares', path: '/ejemplares', icon: '🐄' },
    { label: 'Reproducción', path: '/reproduccion', icon: '❤️' },
    { label: 'Sanidad', path: '/sanidad', icon: '💉' },
    { label: 'Movimientos', path: '/movimientos', icon: '🔀' },
  ]},
  { title: 'Genética', items: [
    { label: 'Catálogo de toros', path: '/toros', icon: '🧬' },
    { label: 'Inventario de semen', path: '/semen', icon: '🧪' },
  ]},
  { title: 'Análisis', items: [
    { label: 'Reportes', path: '/reportes', icon: '📊' },
  ]},
  { title: 'Configuración', items: [
    { label: 'Catálogos', path: '/catalogos', icon: '⚙️' },
    { label: 'Dueños', path: '/duenos', icon: '👥' },
    { label: 'Establecimientos', path: '/establecimientos', icon: '📍' },
    { label: 'SAG', path: '/sag', icon: '📋' },
  ]},
];
```

- [ ] **Step 4: Crear `placeholder.component.ts`**

Create `apps/frontend/src/app/pages/placeholder.component.ts`:

```ts
import { Component, inject } from '@angular/core';
import { ActivatedRoute } from '@angular/router';

@Component({
  selector: 'sgg-placeholder',
  standalone: true,
  template: `
    <div class="p-8">
      <h1 class="text-2xl font-extrabold">{{ title }}</h1>
      <p class="mt-2" style="color:var(--text-muted)">Pantalla en construcción.</p>
    </div>
  `,
})
export class PlaceholderComponent {
  title = inject(ActivatedRoute).snapshot.data['title'] ?? 'SGG';
}
```

- [ ] **Step 5: Crear `shell.component.ts`**

Create `apps/frontend/src/app/shell/shell.component.ts`:

```ts
import { Component, signal } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { NAV_ITEMS } from './nav-items';

const KEY = 'sgg.nav.collapsed';

@Component({
  selector: 'sgg-shell',
  standalone: true,
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <div class="flex h-full">
      <aside class="flex flex-col gap-1 p-3 border-r"
             [style.width.px]="collapsed() ? 64 : 220"
             style="background:var(--surface); border-color:var(--border)">
        <button (click)="toggle()" class="mb-3 self-start rounded px-2 py-1"
                style="color:var(--primary)">☰</button>
        @for (group of nav; track group.title) {
          @if (!collapsed()) {
            <div class="mt-3 mb-1 text-xs uppercase tracking-wide"
                 style="color:var(--primary-strong)">{{ group.title }}</div>
          }
          @for (item of group.items; track item.path) {
            <a data-nav [routerLink]="item.path" routerLinkActive="active-nav"
               class="rounded px-2 py-2 text-sm no-underline"
               style="color:var(--text-muted)">
              <span>{{ item.icon }}</span>
              @if (!collapsed()) { <span class="ml-2">{{ item.label }}</span> }
            </a>
          }
        }
      </aside>
      <main class="flex-1 overflow-auto"><router-outlet /></main>
    </div>
  `,
  styles: [`.active-nav{background:var(--surface-2);color:var(--text)!important;}`],
})
export class ShellComponent {
  nav = NAV_ITEMS;
  collapsed = signal(localStorage.getItem(KEY) === '1');
  toggle() {
    this.collapsed.update(v => !v);
    localStorage.setItem(KEY, this.collapsed() ? '1' : '0');
  }
}
```

- [ ] **Step 6: Cablear rutas y `app.component`**

Replace `apps/frontend/src/app/app.routes.ts`:

```ts
import { Routes } from '@angular/router';
import { ShellComponent } from './shell/shell.component';
import { PlaceholderComponent } from './pages/placeholder.component';

const page = (title: string) => ({
  path: title.toLowerCase(),
  component: PlaceholderComponent,
  data: { title },
});

export const routes: Routes = [
  {
    path: '',
    component: ShellComponent,
    children: [
      { path: '', redirectTo: 'inicio', pathMatch: 'full' },
      { path: 'inicio', component: PlaceholderComponent, data: { title: 'Inicio' } },
      { path: 'ejemplares', component: PlaceholderComponent, data: { title: 'Ejemplares' } },
      { path: 'reproduccion', component: PlaceholderComponent, data: { title: 'Reproducción' } },
      { path: 'sanidad', component: PlaceholderComponent, data: { title: 'Sanidad' } },
      { path: 'movimientos', component: PlaceholderComponent, data: { title: 'Movimientos' } },
      { path: 'toros', component: PlaceholderComponent, data: { title: 'Catálogo de toros' } },
      { path: 'semen', component: PlaceholderComponent, data: { title: 'Inventario de semen' } },
      { path: 'reportes', component: PlaceholderComponent, data: { title: 'Reportes' } },
      { path: 'catalogos', component: PlaceholderComponent, data: { title: 'Catálogos' } },
      { path: 'duenos', component: PlaceholderComponent, data: { title: 'Dueños' } },
      { path: 'establecimientos', component: PlaceholderComponent, data: { title: 'Establecimientos' } },
      { path: 'sag', component: PlaceholderComponent, data: { title: 'SAG' } },
    ],
  },
];
```

Replace `apps/frontend/src/app/app.component.html` with:

```html
<router-outlet />
```

Ensure `apps/frontend/src/app/app.component.ts` imports `RouterOutlet` (standalone).

- [ ] **Step 7: Verificar que pasa**

Run (desde `apps/frontend`): `npm test -- --watch=false`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add apps/frontend/src
git commit -m "feat(frontend): shell con nav rail colapsable y rutas placeholder"
```

---

### Task 10: Frontend — Dockerfiles (build estático + dev)

**Files:**
- Create: `apps/frontend/Dockerfile`
- Create: `apps/frontend/Dockerfile.dev`

**Interfaces:**
- Produces: imagen que compila Angular a estáticos en `/dist` (consumida por nginx en Task 11); build dev con `ng serve`.

- [ ] **Step 1: `Dockerfile` (build de estáticos)**

Create `apps/frontend/Dockerfile`:

```dockerfile
FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM alpine:3.20 AS dist
COPY --from=build /app/dist/frontend/browser /dist
```

- [ ] **Step 2: `Dockerfile.dev`**

Create `apps/frontend/Dockerfile.dev`:

```dockerfile
FROM node:22-alpine
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
EXPOSE 4200
ENTRYPOINT ["npm", "start", "--", "--host", "0.0.0.0", "--poll", "1000"]
```

- [ ] **Step 3: Commit**

```bash
git add apps/frontend/Dockerfile apps/frontend/Dockerfile.dev
git commit -m "build(frontend): Dockerfiles de build estático y dev"
```

---

### Task 11: Infra — nginx (sirve SPA, proxy /api, inyecta token)

**Files:**
- Create: `infra/nginx/nginx.conf`
- Create: `infra/nginx/Dockerfile`

**Interfaces:**
- Consumes: estáticos de `apps/frontend` (montados en `/usr/share/nginx/html`), backend en `backend:${SGG_BACKEND_PORT}`, token `SGG_API_TOKEN`.
- Produces: imagen nginx que sirve la SPA en `/`, hace proxy `/api/` → backend inyectando `X-API-Token`, y expone `/health` del backend.

- [ ] **Step 1: `nginx.conf` (template con envsubst)**

Create `infra/nginx/nginx.conf`:

```nginx
server {
    listen 80;
    server_name _;
    root /usr/share/nginx/html;
    index index.html;

    location /api/ {
        proxy_set_header X-API-Token "${SGG_API_TOKEN}";
        proxy_set_header Host $host;
        proxy_pass http://backend:${SGG_BACKEND_PORT};
    }

    location = /health {
        proxy_pass http://backend:${SGG_BACKEND_PORT}/health;
    }

    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

- [ ] **Step 2: `Dockerfile` (usa la plantilla nativa de nginx)**

Create `infra/nginx/Dockerfile`:

```dockerfile
FROM nginx:1.27-alpine
# nginx aplica envsubst a los .template usando las env presentes en el contenedor
COPY nginx.conf /etc/nginx/templates/default.conf.template
```

> nginx expande `${SGG_API_TOKEN}` y `${SGG_BACKEND_PORT}` desde el entorno del contenedor al arrancar (mecanismo `/etc/nginx/templates` oficial de la imagen).

- [ ] **Step 3: Commit**

```bash
git add infra/nginx
git commit -m "feat(infra): nginx sirve SPA + proxy /api con inyección de token"
```

---

### Task 12: Deployer — poller de GitHub main

**Files:**
- Create: `deployer/go.mod`
- Create: `deployer/main.go`
- Test: `deployer/interval_test.go`
- Create: `deployer/Dockerfile`

**Interfaces:**
- Consumes env: `DEPLOYER_REPO_URL`, `DEPLOYER_BRANCH`, `DEPLOYER_INTERVAL_SECONDS`, `DEPLOYER_WORKDIR`, `DEPLOYER_GITHUB_TOKEN`.
- Produces: proceso que cada N segundos hace `git fetch` + compara `origin/<branch>`; si hay cambios, `git pull --ff-only` y `docker compose -f docker-compose.yml -f docker-compose.prd.yml up -d --build` en `DEPLOYER_WORKDIR`.
- Produces: `func parseInterval(s string) time.Duration` (default 300s, mínimo 60s) — probada por unit test.

- [ ] **Step 1: Escribir el test que falla**

Create `deployer/interval_test.go`:

```go
package main

import (
	"testing"
	"time"
)

func TestParseInterval(t *testing.T) {
	cases := map[string]time.Duration{
		"":     300 * time.Second,
		"600":  600 * time.Second,
		"10":   60 * time.Second, // mínimo 60
		"abc":  300 * time.Second,
	}
	for in, want := range cases {
		if got := parseInterval(in); got != want {
			t.Errorf("parseInterval(%q)=%v want %v", in, got, want)
		}
	}
}
```

- [ ] **Step 2: Inicializar módulo y verificar fallo**

Run (desde `deployer`): `go mod init sgg-deployer && go test ./...`
Expected: FAIL (`parseInterval` indefinido).

- [ ] **Step 3: Implementar `main.go`**

Create `deployer/main.go`:

```go
package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func parseInterval(s string) time.Duration {
	if s == "" {
		return 300 * time.Second
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 60 {
		if err != nil {
			return 300 * time.Second
		}
		return 60 * time.Second
	}
	return time.Duration(n) * time.Second
}

func run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func poll(ctx context.Context, dir, branch string) {
	if _, err := run(ctx, dir, "git", "fetch", "origin", branch); err != nil {
		log.Printf("fetch: %v", err)
		return
	}
	local, _ := run(ctx, dir, "git", "rev-parse", "HEAD")
	remote, _ := run(ctx, dir, "git", "rev-parse", "origin/"+branch)
	if local == remote {
		return
	}
	log.Printf("nuevo commit en %s: %s -> %s", branch, local, remote)
	if out, err := run(ctx, dir, "git", "pull", "--ff-only", "origin", branch); err != nil {
		log.Printf("pull: %v\n%s", err, out)
		return
	}
	out, err := run(ctx, dir, "docker", "compose",
		"-f", "docker-compose.yml", "-f", "docker-compose.prd.yml",
		"up", "-d", "--build")
	if err != nil {
		log.Printf("compose up: %v\n%s", err, out)
		return
	}
	log.Printf("deploy OK")
}

func main() {
	dir := os.Getenv("DEPLOYER_WORKDIR")
	branch := os.Getenv("DEPLOYER_BRANCH")
	if branch == "" {
		branch = "main"
	}
	interval := parseInterval(os.Getenv("DEPLOYER_INTERVAL_SECONDS"))
	log.Printf("deployer: dir=%s branch=%s cada %s", dir, branch, interval)

	ctx := context.Background()
	t := time.NewTicker(interval)
	defer t.Stop()
	poll(ctx, dir, branch)
	for range t.C {
		poll(ctx, dir, branch)
	}
}
```

- [ ] **Step 4: Verificar que pasa**

Run (desde `deployer`): `go test ./... && go vet ./...`
Expected: PASS.

- [ ] **Step 5: `Dockerfile` (incluye git y docker CLI)**

Create `deployer/Dockerfile`:

```dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/deployer .

FROM docker:27-cli
RUN apk add --no-cache git
COPY --from=build /out/deployer /deployer
ENTRYPOINT ["/deployer"]
```

- [ ] **Step 6: Commit**

```bash
git add deployer/
git commit -m "feat(deployer): poller de GitHub main con deploy por compose"
```

---

### Task 13: Orquestación — Compose, overlays, Makefile e integración

**Files:**
- Create: `docker-compose.yml`, `docker-compose.dev.yml`, `docker-compose.prd.yml`
- Create: `Makefile`

**Interfaces:**
- Consumes: todo lo anterior (imágenes backend, migrate, frontend, nginx, deployer) y `.env`.
- Produces: `make up` levanta db → migrate (one-shot) → backend → nginx (con SPA), accesible en `http://localhost:${SGG_HTTP_PORT}`.

- [ ] **Step 1: `docker-compose.yml` (base)**

Create `docker-compose.yml`:

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: ${SGG_DB_NAME}
      POSTGRES_USER: ${SGG_DB_USER}
      POSTGRES_PASSWORD: ${SGG_DB_PASSWORD}
    volumes:
      - sgg_pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${SGG_DB_USER} -d ${SGG_DB_NAME}"]
      interval: 5s
      timeout: 3s
      retries: 20

  migrate:
    build:
      context: ./apps/backend
      dockerfile: Dockerfile.migrate
    environment:
      SGG_API_TOKEN: ${SGG_API_TOKEN}
      SGG_DB_HOST: ${SGG_DB_HOST}
      SGG_DB_PORT: ${SGG_DB_PORT}
      SGG_DB_NAME: ${SGG_DB_NAME}
      SGG_DB_USER: ${SGG_DB_USER}
      SGG_DB_PASSWORD: ${SGG_DB_PASSWORD}
      SGG_MIGRATIONS_DIR: /migrations
    volumes:
      - ./database/migrations:/migrations:ro
    depends_on:
      db:
        condition: service_healthy

  backend:
    build:
      context: ./apps/backend
      dockerfile: Dockerfile
    environment:
      SGG_ENV: ${SGG_ENV}
      SGG_API_TOKEN: ${SGG_API_TOKEN}
      SGG_BACKEND_PORT: ${SGG_BACKEND_PORT}
      SGG_DB_HOST: ${SGG_DB_HOST}
      SGG_DB_PORT: ${SGG_DB_PORT}
      SGG_DB_NAME: ${SGG_DB_NAME}
      SGG_DB_USER: ${SGG_DB_USER}
      SGG_DB_PASSWORD: ${SGG_DB_PASSWORD}
    depends_on:
      migrate:
        condition: service_completed_successfully
      db:
        condition: service_healthy

  nginx:
    build:
      context: ./infra/nginx
    environment:
      SGG_API_TOKEN: ${SGG_API_TOKEN}
      SGG_BACKEND_PORT: ${SGG_BACKEND_PORT}
    volumes:
      - frontend_dist:/usr/share/nginx/html:ro
    ports:
      - "${SGG_HTTP_PORT}:80"
    depends_on:
      - backend

volumes:
  sgg_pgdata:
  frontend_dist:
```

- [ ] **Step 2: `docker-compose.dev.yml` (overlay dev)**

Create `docker-compose.dev.yml`:

```yaml
services:
  db:
    ports:
      - "127.0.0.1:${SGG_DB_PORT}:5432"

  backend:
    build:
      dockerfile: Dockerfile.dev
    volumes:
      - ./apps/backend:/src

  frontend:
    build:
      context: ./apps/frontend
      dockerfile: Dockerfile.dev
    volumes:
      - ./apps/frontend:/app
      - /app/node_modules
    ports:
      - "127.0.0.1:4200:4200"
```

> En dev el frontend corre con `ng serve` (puerto 4200). nginx sigue sirviendo el volumen `frontend_dist`; para dev se puede visitar 4200 directo. El overlay prd construye los estáticos al volumen.

- [ ] **Step 3: `docker-compose.prd.yml` (overlay prd)**

Create `docker-compose.prd.yml`:

```yaml
services:
  frontend:
    build:
      context: ./apps/frontend
      dockerfile: Dockerfile
    volumes:
      - frontend_dist:/dist
    command: ["sh", "-c", "cp -r /dist/. /shared/ && echo copiado"]
    # El build deja estáticos en /dist; se copian al volumen compartido con nginx.

  deployer:
    build:
      context: ./deployer
    environment:
      DEPLOYER_REPO_URL: ${DEPLOYER_REPO_URL}
      DEPLOYER_BRANCH: ${DEPLOYER_BRANCH}
      DEPLOYER_INTERVAL_SECONDS: ${DEPLOYER_INTERVAL_SECONDS}
      DEPLOYER_WORKDIR: ${DEPLOYER_WORKDIR}
      DEPLOYER_GITHUB_TOKEN: ${DEPLOYER_GITHUB_TOKEN}
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - ${DEPLOYER_WORKDIR}:${DEPLOYER_WORKDIR}
    restart: unless-stopped
```

> Nota de implementación: el mecanismo exacto de publicación de estáticos frontend→nginx (volumen compartido vs copiar los estáticos dentro de la imagen nginx) se decide al ejecutar. **Alternativa recomendada:** que el `Dockerfile` de nginx haga `COPY --from` del build del frontend (multi-stage) en prd, eliminando el volumen `frontend_dist`. Si se adopta, ajustar `docker-compose.yml` quitando el volumen y el servicio `frontend` de prd. Documentar la decisión en `docs/ARCHITECTURE.md`.

- [ ] **Step 4: `Makefile`**

Create `Makefile`:

```makefile
SHELL := /bin/bash
ENV_FILE := .env
COMPOSE := docker compose --env-file $(ENV_FILE) -f docker-compose.yml

ifeq ($(SGG_ENV),prd)
  COMPOSE += -f docker-compose.prd.yml
else
  COMPOSE += -f docker-compose.dev.yml
endif

.PHONY: help setup-env doctor up down down-v ps logs logs-backend logs-frontend db-migrate config

help:
	@grep -E '^[a-zA-Z_-]+:.*?##' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}{printf "  %-16s %s\n", $$1, $$2}'

setup-env: ## Copia .env.example a .env
	@test -f $(ENV_FILE) || (cp .env.example $(ENV_FILE) && chmod 600 $(ENV_FILE) && echo "creado .env")

doctor: ## Valida .env y overlay
	@test -f $(ENV_FILE) || { echo "falta .env (corre make setup-env)"; exit 1; }
	@grep -q '^SGG_API_TOKEN=' $(ENV_FILE) || { echo "falta SGG_API_TOKEN"; exit 1; }
	@echo "OK: .env presente y con token"

up: doctor ## Levanta el stack
	$(COMPOSE) up -d --build

down: ## Baja el stack (preserva volúmenes)
	$(COMPOSE) down

down-v: ## Baja el stack y BORRA volúmenes
	$(COMPOSE) down -v

ps: ## Estado de servicios
	$(COMPOSE) ps

logs: ## Logs de todo
	$(COMPOSE) logs -f

logs-backend: ## Logs del backend
	$(COMPOSE) logs -f backend

logs-frontend: ## Logs del frontend
	$(COMPOSE) logs -f frontend

db-migrate: ## Corre migraciones a mano
	$(COMPOSE) run --rm migrate

config: ## Muestra el compose interpolado
	$(COMPOSE) config
```

> `SGG_ENV` se lee del entorno del shell para elegir overlay. En dev basta `make up`. Para prd: `SGG_ENV=prd make up`.

- [ ] **Step 5: Verificación de integración (levantar el stack)**

Run:
```bash
make setup-env
make up
```
Then verify:
```bash
# migrate corrió y backend está arriba
docker compose --env-file .env -f docker-compose.yml -f docker-compose.dev.yml logs migrate | grep "migraciones aplicadas"
curl -s http://localhost:8090/health
# -> {"status":"ok"}
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8090/api/v1/ping
# -> 200  (nginx inyectó el token)
```
Expected: `/health` responde `{"status":"ok"}` y `/api/v1/ping` responde `200` a través de nginx (token inyectado). La SPA carga en `http://localhost:8090` con el nav rail y tema oscuro.

- [ ] **Step 6: Verificar el gate de token directo al backend**

Run:
```bash
docker compose --env-file .env -f docker-compose.yml -f docker-compose.dev.yml exec backend wget -qO- --server-response http://localhost:8080/api/v1/ping 2>&1 | grep "401" && echo "gate OK (401 sin token)"
```
Expected: sin el header el backend responde 401.

- [ ] **Step 7: Actualizar CHANGELOG y commit**

Marca P0 como entregado en `CHANGELOG.md` (mueve el bullet a una sección con fecha si corresponde).

```bash
git add docker-compose.yml docker-compose.dev.yml docker-compose.prd.yml Makefile CHANGELOG.md
git commit -m "feat(infra): compose + overlays + Makefile; stack levanta con make up"
```

---

## Self-Review (cobertura del spec por P0)

- **Arquitectura/stack (spec §3):** Tasks 1–13 cubren monorepo, capas, overlays, servicios. ✓
- **Migraciones auto-aplicadas (spec §5, §7):** Task 5/6 (runner) + Task 13 (`migrate` one-shot con `depends_on: service_completed_successfully`). ✓
- **Seguridad token (spec §7):** Task 4 (middleware) + Task 11 (nginx inyecta) + Task 13 (verificación 401/200). ✓
- **UI tema oscuro + nav rail (spec §6):** Tasks 8–9. ✓
- **Deployer poller (spec §7):** Task 12 + overlay prd (Task 13). ✓
- **Postgres persistente (spec §3):** volumen `sgg_pgdata` (Task 13). ✓
- **Fuera de P0 (por diseño de fases):** modelo de dominio (ejemplares, semen, termos, reproducción, sanidad, movimientos, reportes, seed) → Planes P1–P6. El esquema `sgg` se crea vacío en la migración inicial; las tablas llegan en P1+.

**Placeholder scan:** sin TBD/TODO en pasos de código; la única nota de decisión abierta (publicación de estáticos frontend→nginx en prd, Task 13 Step 3) está acotada con una alternativa recomendada concreta y acción de documentación.

**Type consistency:** `config.Config`/`DSN()`, `migrate.Migration`/`Pending`/`LoadDir`/`Apply`, `middleware.RequireToken`, `httpserver.New`, `db.NewPool`, `NAV_ITEMS`/`NavGroup` usados consistentemente entre tareas. ✓
