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
