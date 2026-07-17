# ARCHITECTURE — SGG

## 3. Arquitectura y stack

Monorepo autocontenido, front y back separados, orquestado por Docker Compose.

```
sgg/
├── apps/
│   ├── backend/          Go 1.22+ / Gin — API REST /api/v1/*
│   └── frontend/         Angular 22 + Tailwind 4 (SPA)
├── database/
│   ├── migrations/       forward-only, orden lexicográfico, self-registro en meta.migracion
│   └── seed/             importador de los Excel (carga inicial)
├── deployer/             servicio Go que hace polling de main en GitHub
├── infra/
│   └── nginx/            router: sirve SPA + proxy /api → backend, inyecta X-API-Token
├── base/                 Excel fuente (ya existe)
├── docs/
├── docker-compose.yml            base (db, migrate, backend, nginx)
├── docker-compose.dev.yml        overlay dev (bind mounts, hot-reload, frontend :4200)
├── docker-compose.prd.yml        overlay prd (deployer, seguro)
├── Makefile
├── .env.example / .env (gitignored, chmod 600)
└── CLAUDE.md
```

### Componentes

| Componente | Responsabilidad | Depende de |
| --- | --- | --- |
| `backend` (Gin) | API REST del dominio, validación, reglas de negocio, exportaciones | postgres |
| `postgres` | persistencia (volumen persistente) | — |
| `migrate` | one-shot: aplica migraciones y termina | postgres |
| `nginx` | único puerto público; sirve la SPA (embebida en su propia imagen) + proxy `/api`; inyecta `X-API-Token` | backend |
| `deployer` | poll de GitHub main → `docker compose up -d --build` (solo overlay prd) | docker socket |

**Publicación del frontend (decisión tomada):** la imagen de `nginx` (`infra/nginx/Dockerfile`) es
multi-stage: compila la SPA (`node:22-alpine` → `npm run build`) y copia
`dist/frontend/browser` a `/usr/share/nginx/html` en la misma imagen. No existe volumen
compartido `frontend_dist` ni un servicio base `frontend` — nginx embebe el build en tiempo de
`docker build`, así que cada rebuild de la imagen de nginx reconstruye la SPA. En **dev** se agrega
además un servicio `frontend` (overlay `docker-compose.dev.yml`) que corre `ng serve` con
bind mount y hot-reload en `127.0.0.1:4200`, solo como vista de desarrollo en vivo — la app en
`http://localhost:${SGG_HTTP_PORT}` siempre la sirve nginx con el build embebido.

El backend organiza cada módulo de dominio como paquete con capas `handlers → services →
repositories`. La lógica de negocio vive solo en `services`. Acceso a Postgres con `pgx`.

Selección de overlay por `SGG_ENV` (`dev`/`prd`) en `.env`. Solo `nginx` publica puertos al host.

## 6. Frontend (UI/UX)

- Angular 22 + Tailwind 4, SPA.
- **Estilo:** agro moderno en **modo oscuro permanente**. Base azul-carbón (fondo azul noche muy
  oscuro, superficies slate), primario azul-teal, acento ocre/tierra reservado para alertas
  (stock bajo, nitrógeno bajo, partos lejanos). Tarjetas redondeadas, tipografía nítida, aire.
- **Layout:** nav rail lateral colapsable (estado persistido), subtítulo de ruta dinámico.
- **Mapa de navegación:**
  - **Operación:** Inicio (dashboard), Ejemplares (listado faceteado + ficha), Reproducción,
    Sanidad, Movimientos.
  - **Genética:** Catálogo de toros, Inventario de semen (incluye termos/nitrógeno).
  - **Análisis:** Reportes.
  - **Configuración** (abajo del rail): Catálogos, Dueños, Establecimientos, SAG.
- **Inicio:** dashboard operativo con KPIs (existencias, preñeces activas, partos ≤30 días, dosis
  de semen), lista de partos próximos, stock de semen bajo y alertas de termo.
- Ficha de ejemplar con pestañas/secciones: datos + SAG + DIIO (con acción de cambio de arete) +
  genealogía + historial reproductivo + sanidad + movimientos.
- Cliente HTTP con interceptor que agrega el token cuando aplique (en despliegue lo inyecta nginx).

## 7. Infraestructura, deploy y seguridad

### Docker Compose

- `db` — Postgres, volumen persistente; no publica puerto en prd (en dev opcional a `127.0.0.1`).
- `migrate` — one-shot: aplica `database/migrations/` en orden lexicográfico, registra en
  `meta.migracion`, termina. `backend` hace `depends_on: { migrate: service_completed_successfully }`.
- `backend` — Go/Gin, sin puerto público, lee `.env`.
- `nginx` — único servicio público (80/443); construye (multi-stage) y sirve la SPA embebida +
  proxy `/api/*` → backend; inyecta `X-API-Token` hacia el backend.
- `deployer` — Go; monta el docker socket; polling de `main` en GitHub cada N minutos (solo prd).

### Overlays por `SGG_ENV`

- `dev` — bind mounts + hot-reload (backend con `air`), servicio adicional `frontend` (`ng serve`
  en `127.0.0.1:4200` como vista de desarrollo en vivo), puertos a localhost, token de dev.
- `prd` — agrega `deployer`; imágenes construidas, volúmenes persistentes, solo nginx expone
  puerto.

### Deployer (poller)

- Cada N min: `git fetch` + comparación de `main`; si hay commits nuevos → `git pull --ff-only` +
  `docker compose -f docker-compose.yml -f docker-compose.prd.yml up -d --build` en `/opt/sgg`.
- El `up` incluye `migrate`, así las **migraciones se aplican solas en cada deploy** antes del backend.
- `dev` = rama de trabajo; `main` = producción. Promoción por **fast-forward**.
- Config por env: rama, intervalo, ruta del working tree (`DEPLOYER_BRANCH`,
  `DEPLOYER_INTERVAL_SECONDS`, `DEPLOYER_WORKDIR`).
- **Bootstrap (una sola vez, antes del primer deploy):** el operador clona el repo manualmente en
  `DEPLOYER_WORKDIR` del host prd, usando sus propias credenciales (recomendado: deploy key SSH, o
  `gh auth` / un credential helper de git configurado en el host). El deployer **nunca maneja
  tokens ni URLs con credenciales embebidas**: si `DEPLOYER_WORKDIR` no es un repo git al arrancar,
  falla con un mensaje claro en vez de clonar. A partir de ahí solo hace `fetch`/`pull --ff-only`/
  `compose up` sobre el `origin` ya configurado.

### Seguridad (red privada + token de API)

- Middleware Gin exige `X-API-Token` en todas las rutas `/api/v1/*`; 401 si falta/no coincide con
  `SGG_API_TOKEN`. `/health` abierto.
- La SPA queda accesible en red privada; nginx inyecta el token en el proxy, así el navegador no
  maneja el secreto. Integraciones directas a la API usan el mismo token.
- Token distinto por entorno; `.env` gitignored y `chmod 600`. **Sin login de usuarios.**

### Makefile

`help`, `setup-env`, `doctor` (valida `.env` + overlay), `up`, `down`, `ps`, `logs`,
`logs-backend/-frontend`, `db-migrate`, `db-ping`, `seed`, `exec-backend/-frontend`, `config`.

## Design System — Paleta de colores

Tema oscuro permanente con la siguiente paleta:

| Elemento | Color | Hex |
| --- | --- | --- |
| Fondo principal | Azul carbón profundo | `#0a0f1a` |
| Superficie primaria | Azul-gris oscuro | `#0d1526` |
| Superficie secundaria | Azul-gris medio | `#101a30` |
| Borde | Azul-gris medio-claro | `#1e2c49` |
| Primario (interacción) | Teal/cian | `#3aa6c9` |
| Acento (alertas) | Ocre/tierra | `#d9a24a` |
| Texto principal | Gris claro | `#e3e9f2` |
| Texto secundario | Gris medio | `#7e8ea8` |

Aplicar en Tailwind 4 extendiendo `theme.extend.colors`. Alertas de "stock bajo" y "nitrógeno bajo" usan acento ocre; actividad normal y transiciones usan primario teal.

## 8. API — Endpoints P1 (dominio: catálogos + ejemplar)

Todas las rutas cuelgan de `/api/v1` y exigen `X-API-Token` (inyectado por nginx). Verificado
extremo a extremo contra el stack real el 17-07-2026 (ver `.superpowers/sdd/task-11-report.md`).

### Catálogos

Cada catálogo (`especies`, `razas`, `tipos-animal`, `duenos`, `establecimientos`,
`productos-sanitarios`) expone el mismo CRUD:

- `GET /especies` / `GET /razas` / `GET /tipos-animal` / `GET /duenos` / `GET /establecimientos` /
  `GET /productos-sanitarios` — listado (array plano, sin envelope de paginación).
- `GET /{catalogo}/:id` — detalle.
- `POST /{catalogo}` — alta (201).
- `PUT /{catalogo}/:id` — edición (200).

`especies` incluye los flags de dominio `usa_genetica`, `usa_ia`, `usa_diio` (gatillan qué
secciones aplican en la ficha del ejemplar según la especie).

### Ejemplares (unificado, multi-especie)

- `GET /ejemplares` — listado faceteado (filtros `especie_id`, `dueno_id`, `establecimiento_id`,
  `estado`, `estado_reproductivo`, `con_diio`, búsqueda `buscar`) + paginación (`limit`/`offset`).
  Respuesta: envelope `{ "data": [...], "meta": { "limit", "offset", "total" } }`.
- `POST /ejemplares` — alta (201). Identidad: `id` uuid + `codigo_interno` (llave visible al
  usuario, no el DIIO).
- `GET /ejemplares/:id` — **ficha completa**: datos base + `sag` (bloque SAG, nullable) +
  `diio_vigente` (el DIIO activo, `fecha_baja` nula) + `diios` (historial completo, más reciente
  primero).
- `PUT /ejemplares/:id` — edición de datos base.
- `GET|PUT /ejemplares/:id/sag` — bloque SAG (Pabco, categoría, establecimiento de nacimiento,
  historial de anabólicos, `existe_en_sag`).
- `GET /ejemplares/:id/diios` — historial de DIIO.
- `POST /ejemplares/:id/diios/asignar` — asigna el primer DIIO (201). Invariante: solo puede haber
  **un DIIO vigente** (`fecha_baja IS NULL`) por ejemplar; un segundo intento sin dar de baja el
  vigente responde `409 conflicto`.
- `POST /ejemplares/:id/diios/cambiar` — cambio de arete (caída física, no reemplazo de animal):
  da de baja el vigente (`fecha_baja = hoy`) y asigna el nuevo en una transacción (201).
- `GET /ejemplares/:id/genealogia` — árbol ascendente (madre/padre vía auto-referencia en
  `ejemplar`); query opcional `niveles`. Sin padres asignados, responde un nodo hoja
  (`{ "id", "codigo_interno" }`).

### Envelope de error

Todos los errores usan el mismo formato, con el `code` mapeado del error de dominio:

```json
{ "error": { "code": "no_encontrado" | "conflicto" | "validacion" | "interno", "mensaje": "..." } }
```

| HTTP | `code` | Cuándo |
| --- | --- | --- |
| 400 | `validacion` | cuerpo inválido o regla de negocio violada |
| 404 | `no_encontrado` | recurso no existe |
| 409 | `conflicto` | viola una invariante (p.ej. DIIO vigente duplicado) |
| 500 | `interno` | error no mapeado |

### Paginación (listados faceteados)

```json
{ "data": [ /* items */ ], "meta": { "limit": 50, "offset": 0, "total": 1 } }
```

`limit`/`offset` se leen de los query params (`httpx.ParsePage`); `total` es el conteo total de la
consulta filtrada (no del `data` devuelto). Los listados simples de catálogo (`GET /especies`,
etc.) devuelven un array plano, sin este envelope.
