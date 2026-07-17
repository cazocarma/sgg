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
├── docker-compose.yml            base (db, migrate, backend, frontend, nginx, deployer)
├── docker-compose.dev.yml        overlay dev (bind mounts, hot-reload)
├── docker-compose.prd.yml        overlay prd (volúmenes persistentes, seguro)
├── Makefile
├── .env.example / .env (gitignored, chmod 600)
└── CLAUDE.md
```

### Componentes

| Componente | Responsabilidad | Depende de |
| --- | --- | --- |
| `backend` (Gin) | API REST del dominio, validación, reglas de negocio, exportaciones | postgres |
| `frontend` (Angular 22) | SPA, servida como estáticos por nginx | backend (vía nginx) |
| `postgres` | persistencia (volumen persistente) | — |
| `migrate` | one-shot: aplica migraciones y termina | postgres |
| `nginx` | único puerto público; sirve SPA + proxy `/api`; inyecta `X-API-Token` | backend, frontend |
| `deployer` | poll de GitHub main → `docker compose up -d --build` | docker socket |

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
- `frontend` — build Angular servido como estáticos por nginx.
- `nginx` — único servicio público (80/443); sirve SPA + proxy `/api/*` → backend; inyecta
  `X-API-Token` hacia el backend.
- `deployer` — Go; monta el docker socket; polling de `main` en GitHub cada N minutos.

### Overlays por `SGG_ENV`

- `dev` — bind mounts + hot-reload (backend con `air`/reflex, frontend watch), puertos a localhost,
  token de dev.
- `prd` — imágenes construidas, volúmenes persistentes, headers seguros, solo nginx expone puerto.

### Deployer (poller)

- Cada N min: `git fetch` + comparación de `main`; si hay commits nuevos → `git pull --ff-only` +
  `docker compose -f docker-compose.yml -f docker-compose.prd.yml up -d --build` en `/opt/sgg`.
- El `up` incluye `migrate`, así las **migraciones se aplican solas en cada deploy** antes del backend.
- `dev` = rama de trabajo; `main` = producción. Promoción por **fast-forward**.
- Config por env: repo URL, rama, intervalo, ruta del working tree, token de GitHub (repo privado).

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
