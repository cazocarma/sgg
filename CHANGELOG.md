# Changelog

Formato: Keep a Changelog. Fechas DD-MM-YYYY.

## [Unreleased]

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
