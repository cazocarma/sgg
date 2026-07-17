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
