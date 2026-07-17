# SGG — Sistema de Gestión Ganadera · Diseño

- **Fecha:** 2026-07-17
- **Estado:** Diseño aprobado (brainstorming) — pendiente plan de implementación
- **Repo:** https://github.com/cazocarma/sgg.git

## 1. Objetivo y contexto

SGG es un sistema de gestión integral para un pequeño productor ganadero multi-especie
(hoy bovino Angus con genética/inseminación artificial y ovino Suffolk con monta natural;
extensible a aves y otras especies). Reemplaza el control actual en planillas Excel
(`base/Ovejería Control.xlsx` y `base/Seguimiento Genético 30-11-2025.xlsx`).

Cubre: catálogo de ejemplares, genealogía, ciclo reproductivo (celo → servicio → diagnóstico →
parto → crías), inseminación artificial con inventario de dosis de semen, gestión del termo
criogénico (nitrógeno), sanidad (procedimientos y medicinas), movimientos (altas/ventas/muertes/
traslados), datos regulatorios SAG (DIIO, PABCO, establecimiento, anabólicos) con exportación, y
reportes.

### Independencia total (regla dura)

SGG es un proyecto **completamente autónomo**. Nos inspiramos en convenciones de otros
proyectos del autor (layout monorepo, contrato de migraciones auto-aplicadas en el deploy,
overlay por variable de entorno, deployer poller), pero **no existe ninguna integración**:
SGG no habla con Keycloak/psc, ni con CDM, ni con ninguna base de datos o servicio externo.
Tiene su propio Postgres, su propio token de acceso y su propio deployer.

## 2. Decisiones de diseño (resumen)

| Tema | Decisión |
| --- | --- |
| Alcance v1 | Sistema completo, organizado en módulos |
| Especies | Ejemplar **unificado** + atributos por especie; `especie` lleva flags de flujo |
| Reproducción | **Ciclo por evento de servicio** (monta natural o IA) |
| Semen | Stock por toro con lotes, ingresos y **descuento automático** en IA |
| Termo/nitrógeno | Termos con cargas de nitrógeno, autonomía, alertas y precio |
| Dueños | Catálogo con reportes por dueño |
| SAG | Campos en la ficha + exportación en formato planilla |
| DIIO | Historial 1:N (no llave natural), procedimiento de cambio/baja de arete |
| Identidad | PK = uuid surrogate + `codigo_interno` desde el nacimiento; DIIO opcional/tardío |
| Datos | Importar los Excel actuales como **seed inicial** (idempotente) |
| Acceso | Red privada + **token de API** (`X-API-Token`), sin login de usuarios |
| Infra | Repo autocontenido: compose + overlays dev/prd + **deployer poller** de GitHub main |
| Migraciones | Auto-aplicadas en el deploy vía servicio one-shot `migrate` |
| Backend | Go 1.22+ / **Gin**, capas handlers → services → repositories, `pgx` |
| Frontend | Angular 22 + **Tailwind 4** |
| Estilo | **Agro moderno en modo oscuro permanente**, base azul-carbón, primario teal, acento ocre para alertas |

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

## 4. Modelo de datos

Esquema `sgg` en Postgres. Esquema `meta` para control de migraciones.

### 4.1 Catálogos (configuración)

- `especie` — bovino, ovino, ave... con flags de flujo: `usa_genetica`, `usa_ia`, `usa_diio`,
  y los que sean necesarios. Define qué bloques/pantallas aplican por especie.
- `raza` — ligada a `especie` (Angus Rojo, Suffolk Down, Texel...).
- `dueno` — catálogo de dueños para reportes por dueño.
- `establecimiento` — predio/campo de nacimiento (para SAG).
- `tipo_animal` — por especie (Vaca/Toro/Ternero; Oveja/Carnero/Cordero).
- `producto_sanitario` — vacunas/antiparasitarios/medicinas.

### 4.2 Ejemplar (unificado)

- `ejemplar` — PK `id` (uuid). Campos comunes:
  - `codigo_interno` (identificador humano presente desde el nacimiento, único en el criadero),
  - `especie_id`, `raza_id`, `tipo_id`, `sexo`, `fecha_nacimiento`,
  - `estado` (Activo/Campo/Vendido/Muerto), `estado_reproductivo` (Vacía/Preñada/Lactancia/Parida),
  - `dueno_id`, `establecimiento_id`,
  - `madre_id` → `ejemplar` (nullable),
  - `padre_id` → `ejemplar` (macho del campo, nullable) **XOR conceptual**
    `reproductor_genetico_id` → `reproductor_genetico` (toro de semen en caso IA, nullable),
  - `observaciones`.
- `ejemplar_sag` (1:1) — datos regulatorios que no dependen del arete: PABCO (sí/no),
  categoría, establecimiento de nacimiento, historial de anabólicos, "existe en registros SAG".
- `ejemplar_diio` (1:N histórico) — `ejemplar_id`, `diio_completo`, `diio_sag`, `diio_formateado`,
  `fecha_asignacion`, `fecha_baja` (nullable), `motivo` (asignación inicial / caída de arete /
  reemplazo / corrección SAG), `observaciones`. **Solo uno vigente** por ejemplar
  (`fecha_baja IS NULL`); índice único **parcial** sobre el DIIO vigente cuando existe.

**Identidad:** el DIIO NO es llave natural (no existe al nacer). La identidad estable es
`id` (uuid) + `codigo_interno`. El DIIO es opcional y se asigna tarde vía evento.

**Genealogía:** una cría de IA apunta a su toro de semen (`reproductor_genetico_id`); una de
monta natural apunta a su macho del campo (`padre_id`). `madre_id` siempre a `ejemplar`.

### 4.3 Genética / semen

- `reproductor_genetico` — catálogo de toros (fuente de IA): nombre, nombre corto, descripción,
  EPDs (`ced`, `bw`, `ww`), padre/madre (texto genealógico), raza.
- `dosis_semen_lote` — ingreso de stock: `reproductor_id`, proveedor, lote, fecha, cantidad,
  `termo_id` (ubicación física).
- `dosis_semen_movimiento` — kardex: ingreso (+) por lote, consumo (−) por IA, ajuste (±).
  El stock por toro se **deriva** del kardex.

### 4.4 Termos / nitrógeno

- `termo` — estanque criogénico: código/nombre, ubicación, capacidad (litros),
  `autonomia_dias` (configurable; auto-estimable desde historial), `umbral_alerta_dias`, estado.
- `termo_carga` — cada carga/recarga: `termo_id`, fecha, litros, **precio**, proveedor, observaciones.

**Estado calculado** (no persistido): a partir de la última carga → días transcurridos,
`fecha_estimada_agotamiento = fecha_carga + autonomia_dias`, días restantes. Autonomía por
defecto configurada; opcionalmente re-estimada con el promedio real entre cargas históricas.

**Alertas:** 🟡 "nitrógeno bajo" cuando días restantes ≤ umbral; 🔴 "requiere recarga" al
alcanzar/pasar la fecha estimada. La alerta destaca cuántas dosis hay en riesgo en ese termo.

### 4.5 Reproducción (ciclo por servicio)

- `celo` — bitácora: `hembra_id`, fecha, observación (gatilla la decisión de servir).
- `servicio` — evento central: `hembra_id`, `metodo` (monta_natural | ia),
  `macho_id` (ejemplar, si monta) **o** `reproductor_id` (si IA), `fecha_servicio`.
  Si IA: exige stock > 0 del toro y **descuenta 1 dosis** (movimiento −) en la misma transacción.
  Actualiza el estado reproductivo de la hembra.
- `diagnostico_prenez` — `servicio_id`, fecha, resultado (preñada/vacía), fecha parto estimada.
- `parto` — `servicio_id`, fecha real, observaciones.
- `cria` — resultante del parto: sexo, peso, DIIO (opcional), `ejemplar_id` (nullable, cuando se
  **promueve** la cría a ejemplar con su genealogía ya enlazada).

### 4.6 Sanidad

- `evento_sanitario` — `ejemplar_id` (o aplicación a lote/todos), fecha, `producto_id`, dosis,
  motivo, responsable, observaciones.

### 4.7 Movimientos

- `movimiento` — `ejemplar_id`, fecha, tipo (Alta/Venta/Muerte/Traslado), motivo,
  destino/comprador, observaciones. Cambia el `estado` del ejemplar.

### 4.8 Control

- `meta.migracion` — control de migraciones aplicadas (self-registro por cada `.sql`).

## 5. Módulos funcionales y API

API REST bajo `/api/v1`. Todas las rutas exigen `X-API-Token` válido (middleware); `/health` abierto.
Respuestas JSON consistentes, paginación en listados, validación en `services`, errores con
código + mensaje en español neutro. Exportaciones Excel con `excelize`.

**Catálogos** — `/especies`, `/razas`, `/duenos`, `/establecimientos`, `/tipos-animal`,
`/productos-sanitarios`: CRUD estándar.

**Ejemplares** — `/ejemplares`:
- `GET /ejemplares` — listado faceteado (especie, raza, dueño, estado, estado reproductivo,
  establecimiento, con/sin DIIO) + búsqueda por código interno / DIIO / nombre.
- `GET /ejemplares/{id}` — ficha completa (datos, SAG, DIIO vigente, genealogía, historiales).
- `POST/PUT /ejemplares` — alta/edición.
- `GET /ejemplares/{id}/genealogia` — árbol ascendente N niveles.

**DIIO** — `/ejemplares/{id}/diios`:
- `GET` — historial.
- `POST .../asignar` — DIIO inicial (motivo=asignación).
- `POST .../cambiar` — cierra el vigente y abre uno nuevo (transaccional).

**Genética / semen** — `/reproductores`, `/semen`, `/termos`:
- `GET/POST/PUT /reproductores` — catálogo de toros (EPDs, genealogía, raza).
- `GET /reproductores/{id}/stock` — stock derivado + alerta stock bajo.
- `POST /semen/ingresos` — ingreso de lote → movimiento (+).
- `POST /semen/ajustes` — ajuste (±) con motivo.
- `GET /semen/movimientos` — kardex filtrable.
- `GET/POST/PUT /termos` — CRUD de termos.
- `POST /termos/{id}/cargas` — registrar carga de nitrógeno (litros, precio, proveedor, fecha).
- `GET /termos/{id}` — estado calculado (última carga, días restantes, agotamiento estimado,
  autonomía estimada, dosis alojadas).
- `GET /termos` — listado con semáforo de alerta.

**Reproducción** — `/servicios`, `/celos`:
- `POST /celos` — bitácora de celo.
- `POST /servicios` — registra servicio (descuenta dosis si IA).
- `POST /servicios/{id}/diagnostico` — diagnóstico de preñez.
- `POST /servicios/{id}/parto` — parto real + crías; opción de promover cría a ejemplar.
- `GET /servicios` — seguimiento (días transcurridos, preñez, fechas parto).

**Sanidad** — `/sanidad`:
- `POST /sanidad` — evento a un ejemplar o a un lote/todos.
- `GET /sanidad` — historial filtrable.

**Movimientos** — `/movimientos`:
- `POST /movimientos` — alta/venta/muerte/traslado; cambia estado del ejemplar.
- `GET /movimientos` — historial.

**Reportes / dashboard** — `/reportes`, `/dashboard`:
- `GET /reportes/inventario` — existencias por especie/dueño/establecimiento/estado.
- `GET /reportes/sag/export` — padrón en formato planilla SAG (Excel).
- `GET /reportes/reproduccion` — preñeces vigentes, partos próximos, tasa de preñez.
- `GET /reportes/semen` — stock por toro, consumo y **costo de nitrógeno por período**.
- `GET /dashboard` — indicadores de inicio (KPIs, partos próximos, stock bajo, alertas de termo).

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

## 8. Seed de datos (migración Excel)

Comando `make seed` (target Go `seed`) lee los dos Excel de `base/` con `excelize` y puebla la BD
**una sola vez** (idempotente). Mapeo:

- **Catálogo Toros** → `reproductor_genetico`.
- **FICHAS** (bovino) → `ejemplar` (código interno = N° Ficha, tipo, raza, fecha nacimiento, dueño,
  estado, genealogía padre=toro/madre) + `ejemplar_diio` (completo/SAG/formateado; DIIO antiguo como
  registro dado de baja) + `ejemplar_sag` (PABCO, establecimiento, anabólicos, categoría) + eventos
  de sanidad (antiparasitario/vacuna con fecha y producto).
- **INSEMINACIONES / PREÑADAS** → `servicio` (IA), `diagnostico_prenez`, `parto` + `cria`.
- **Ovejería · Animales** → `ejemplar` ovino.
- **Ovejería · Reproduccion** → `servicio` (monta natural), diagnóstico, parto.
- **Ovejería · Sanidad** → `evento_sanitario` (incluye caso "Todos" = evento de lote).
- **Ovejería · Movimientos** → `movimiento`.
- **Listas** → catálogos base (razas, tipos, dueños, productos). Especies bovino/ovino con flags.

Referencias faltantes (DIIO/toros no listados) se crean como mínimos y se marcan para revisión.
Datos ambiguos (fechas faltantes, dueños tipo "Mamá") se cargan tal cual y quedan en un reporte
de importación.

## 9. Pruebas

- **Backend (Go):** unit tests en `services` (descuento de dosis en IA, transacción de cambio de
  DIIO, cálculo de estado/alertas del termo, promoción de cría a ejemplar, unicidad parcial del
  DIIO vigente). Tests de repos contra Postgres efímero. `go test -race ./...`.
- **Frontend (Angular):** specs de componentes/servicios clave; lint eslint.
- **Seed:** test que corre el importador sobre `base/` y valida conteos esperados
  (39 fichas, 33 toros, ~49 inseminaciones, 16 ovinos, etc.).
- **CI opcional** (GitHub Actions): typecheck/lint/test por push, no bloqueante para el deployer.

## 10. Documentación inicial

`docs/` con README (arranque), `ARCHITECTURE.md`, `AUTH.md` (modelo token), `CHANGELOG.md`
(Keep a Changelog). `CLAUDE.md` del repo con el estándar propio de SGG.

## 11. Fuera de alcance (v1)

- Login/usuarios y RBAC (acceso por red privada + token).
- Integraciones con sistemas externos (SAP, Keycloak, CDM, etc.).
- App móvil nativa (la SPA debe ser usable en móvil vía responsive).
- Módulo SAG de conciliación/altas-bajas ante organismo (solo campos + exportación en v1).
```
