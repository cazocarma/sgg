package migrate

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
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
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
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
