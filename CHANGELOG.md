# Changelog

Formato: Keep a Changelog. Fechas DD-MM-YYYY.

## [Unreleased]

### Added

- **Frontend de P1** (catálogos + ejemplares), SPA usable de punta a punta:
  - Fundaciones: `provideHttpClient` + interceptores (token en dev vía
    `environment.apiToken`, error → toast) + `proxy.conf.json` (dev: `/api` → `backend:8080`; en
    prod el token lo inyecta nginx, el bundle no lo lleva); `ApiService` base `/api/v1`; modelos TS
    espejo del backend; servicios `CatalogosService` y `EjemplaresService`.
  - Componentes compartidos: `DataTable`, `Pager`, `SearchableCombobox`, `Modal`, `ConfirmDialog`,
    `FormField`, `Dato`, `ToastHost` (+ `ToastService`), sobre un set de clases utilitarias en
    `styles.css`. Shell con subtítulo de ruta dinámico.
  - Catálogos: hub `/catalogos` (especies, razas, tipos de animal, productos sanitarios) con
    mantenedor genérico dirigido por descriptores + activar/desactivar; mantenedores `/duenos` y
    `/establecimientos`; `/sag` informativo (exportación en P5).
  - Ejemplares: listado faceteado (`/ejemplares`) con filtros de catálogo/enum + búsqueda + pager;
    ficha (`/ejemplares/:id`) en secciones (Datos · SAG · DIIO con asignar/cambiar arete en modal ·
    genealogía recursiva); alta/edición (`/ejemplares/nuevo`, `/:id/editar`) de datos + SAG en un
    solo formulario.
  - Inicio (`/inicio`) ligero con conteos derivados del listado (sin depender de `/dashboard`, P5).
  - Tests Vitest: `formatFecha`, `EjemplaresService` (contrato HTTP) y `SearchableCombobox`.
- **Backend**: filtro `raza_id` en `GET /ejemplares` (`Filtro`/`parseFiltro`/`buildWhere` + tests),
  requerido por la barra de filtros del listado.

## [P1] - 17-07-2026

### Added

- Dominio P1 completo: catálogos (`especies` con flags `usa_genetica`/`usa_ia`/`usa_diio`, `razas`,
  `tipos-animal`, `duenos`, `establecimientos`, `productos-sanitarios`) con CRUD uniforme; ejemplar
  unificado multi-especie (`uuid` + `codigo_interno`, punteros nullable a catálogos y
  auto-referencia madre/padre); bloque SAG en la ficha; historial de DIIO con invariante de
  un-solo-vigente y cambio de arete transaccional (`asignar`/`cambiar`); genealogía ascendente;
  listado de ejemplares faceteado (filtros + búsqueda) con envelope `data`/`meta` paginado.
- Migración `202607170002__dominio_p1.sql`, autoaplicada por el runner (`meta.migracion`).
- Verificado extremo a extremo contra el stack real (`make up`): migración aplicada, alta de
  catálogos vía nginx con token, alta de ejemplar, asignación y cambio de DIIO, ficha con 2 DIIO
  (uno vigente), listado faceteado con `meta.total`, invariante 409 en doble asignación de DIIO
  vigente, y genealogía sin padres (nodo hoja). Detalle en `.superpowers/sdd/task-11-report.md`.
- Documentación: `docs/ARCHITECTURE.md` §8 con la lista de endpoints P1, el envelope de error y la
  forma de paginación.

## [P0] - 17-07-2026

### Added

- P0 Fundaciones **completo y verificado**: esqueleto dockerizado (Gin + token + /health), runner
  de migraciones, Postgres, nginx + SPA Angular con tema oscuro azul-carbón, deployer poller.
- Orquestación: `docker-compose.yml` base (`db`, `migrate`, `backend`, `nginx`) +
  `docker-compose.dev.yml` (bind mounts, hot-reload, servicio `frontend` en `:4200` para vista en
  vivo) + `docker-compose.prd.yml` (agrega `deployer`) + `Makefile` (`setup-env`, `doctor`, `up`,
  `down`, `logs*`, `db-migrate`, `config`).
- Imagen de `nginx` reescrita como build multi-stage: compila la SPA (`node:22-alpine`) y la
  embebe en la propia imagen (`/usr/share/nginx/html`); se elimina el volumen compartido
  `frontend_dist` y el servicio base `frontend` (queda solo como servicio de dev para hot-reload).
- `make up` levanta el stack completo (`db` → `migrate` one-shot → `backend` → `nginx` con SPA
  embebida), verificado extremo a extremo: migraciones aplicadas, `/health` OK, `/api/v1/ping` 200
  vía nginx con token inyectado, SPA servida, y 401 confirmado al backend sin token.
