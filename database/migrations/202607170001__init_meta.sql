CREATE SCHEMA IF NOT EXISTS meta;
CREATE SCHEMA IF NOT EXISTS sgg;

CREATE TABLE IF NOT EXISTS meta.migracion (
    nombre       text PRIMARY KEY,
    aplicada_en  timestamptz NOT NULL DEFAULT now()
);
