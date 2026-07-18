# SGG — P1 Frontend (catálogos + ejemplares) · Diseño

- **Fecha:** 2026-07-17
- **Estado:** Aprobado (brainstorming) — pendiente plan de implementación
- **Alcance:** Frontend Angular de todo lo que P1 ya expone en backend

## 1. Objetivo

Dejar **P1 usable de punta a punta** en la SPA: mantenedores de los 6 catálogos + la vertical
completa de ejemplares (listado faceteado, ficha, alta/edición, DIIO/cambio de arete, genealogía)
+ un "Inicio" ligero. El backend de P1 ya está completo; esto construye su interfaz.

Base actual (esqueleto): Angular 22 standalone + signals, Tailwind 4, shell con nav rail
(colapso persistido) y tokens de color oscuro (teal/ocre) en `styles.css`. Todas las rutas
apuntan hoy a `placeholder`. **No hay `HttpClient` provisto ni servicios de API.**

## 2. Decisiones

| Tema | Decisión |
| --- | --- |
| Token de API | El SPA **nunca** lo maneja. Prod: nginx inyecta `X-API-Token`. Dev: `proxy.conf` de `ng serve` proxea `/api` → `backend:8080` agregando el header (el contenedor `frontend` está en la red de compose). Llamadas relativas a `/api/v1/...`. |
| Ficha de ejemplar | Ruta dedicada `/ejemplares/:id`, **secciones apiladas** (Datos · SAG · DIIO · Genealogía). Deep-linkable. |
| Alta/edición ejemplar | Rutas dedicadas `/ejemplares/nuevo` y `/ejemplares/:id/editar` (form grande, no modal). Datos + SAG en el mismo form. |
| DIIO (asignar/cambiar) | Modal desde la ficha (backend transaccional). |
| Catálogos | `/catalogos` = hub agrupado (especie, raza, tipo animal, producto sanitario) con mantenedor inline (tabla + modal). `/duenos` y `/establecimientos` = mantenedores propios. `/sag` = placeholder (exportación en P5). |
| Inicio | Landing ligero con conteos derivados del listado de ejemplares (sin `/dashboard`, que es P5). |
| Componentes | Propios de SGG (no copiados de est/cdc), sobre los tokens de color ya definidos. |

## 3. Fundaciones (base compartida)

- **HTTP**: `provideHttpClient(withFetch())` en `app.config.ts`. `ApiService` fino sobre
  `HttpClient` con base `/api/v1`.
- **Modelos**: interfaces TS espejo de los shapes del backend (verificados contra los handlers Go):
  `Ejemplar`, `EjemplarDetalle`, `Diio`, `Sag`, `NodoGenealogia`, catálogos (`Especie`, `Raza`,
  `TipoAnimal`, `Dueno`, `Establecimiento`, `ProductoSanitario`). Envelopes: colecciones
  `{ data: T[], meta: { limit, offset, total } }`; error `{ error: { code, mensaje } }`.
- **Servicios por dominio**: `EjemplaresService`, `CatalogosService` (con métodos por catálogo).
- **Error/UX global**: `HttpInterceptor` que traduce `error.mensaje` a toast; señal `cargando`
  por vista; señal de error inline.
- **Componentes compartidos**: `DataTableComponent` (columnas, orden, estados vacío/cargando),
  `FiltrosBarComponent` (selects faceteados), `SearchableComboboxComponent`, `ModalComponent`,
  `PagerComponent`, `FormFieldComponent`, `ConfirmDialogComponent`, `ToastHostComponent`.
- **Shell**: activar el subtítulo de ruta dinámico (`data.title` ya viene en las rutas).

## 4. Catálogos

Patrón único de mantenedor: tabla con búsqueda + "Nuevo" → modal con form → toast → refresco.
Activar/desactivar en vez de borrar donde el backend lo soporte.

- **/catalogos** — hub en tarjetas: **especie, raza, tipo animal, producto sanitario**.
  `raza` y `tipo animal` dependen de `especie` (selector en el form).
- **/duenos** — mantenedor de `dueno`.
- **/establecimientos** — mantenedor de `establecimiento`.
- **/sag** — placeholder (P5).

## 5. Ejemplares

- **/ejemplares** — tabla + barra de filtros faceteados (especie, raza, dueño, estado, estado
  reproductivo, establecimiento, con/sin DIIO) + búsqueda (código interno / DIIO / nombre) + pager.
  Fila → ficha.
- **/ejemplares/:id** — ficha en secciones: Datos · SAG · DIIO (vigente + historial, botón
  **Cambiar arete / Asignar DIIO** → modal) · Genealogía (árbol ascendente). Botón **Editar** → ruta.
- **/ejemplares/nuevo**, **/ejemplares/:id/editar** — form completo (datos + SAG), selects desde
  `CatalogosService`, combobox buscable para madre/padre/reproductor genético.

## 6. Inicio

Conteos derivados del listado (total, por especie, por estado) + accesos rápidos (Nuevo ejemplar,
Ejemplares, Catálogos). Se reemplaza por el dashboard real cuando llegue P5.

## 7. Pruebas

- Vitest: servicios de dominio (mapeo de shapes, manejo de error) y componentes clave
  (`DataTable`, `FiltrosBar`, form de ejemplar, modal DIIO).
- Lint eslint/prettier (ya configurados).

## 8. Orden de construcción

Fundaciones → Catálogos → Ejemplares → Inicio.

## 9. Fuera de alcance

- Dashboard real (`/dashboard`, P5), reportes, exportación SAG.
- Módulos P2+ (genética/semen/termos, reproducción, sanidad, movimientos): sus rutas del nav
  siguen en `placeholder`.
</content>
</invoke>
