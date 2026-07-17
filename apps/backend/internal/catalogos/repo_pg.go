package catalogos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgRepo struct{ pool *pgxpool.Pool }

func NewPgRepo(pool *pgxpool.Pool) *PgRepo { return &PgRepo{pool: pool} }

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// --- Especie ---

func (r *PgRepo) List(ctx context.Context) ([]Especie, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, codigo, nombre, usa_genetica, usa_ia, usa_diio, activo
		FROM sgg.especie ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Especie
	for rows.Next() {
		var e Especie
		if err := rows.Scan(&e.ID, &e.Codigo, &e.Nombre, &e.UsaGenetica, &e.UsaIA, &e.UsaDiio, &e.Activo); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PgRepo) Get(ctx context.Context, id int16) (Especie, error) {
	var e Especie
	err := r.pool.QueryRow(ctx, `SELECT id, codigo, nombre, usa_genetica, usa_ia, usa_diio, activo
		FROM sgg.especie WHERE id=$1`, id).
		Scan(&e.ID, &e.Codigo, &e.Nombre, &e.UsaGenetica, &e.UsaIA, &e.UsaDiio, &e.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Especie{}, ErrNotFound
	}
	return e, err
}

func (r *PgRepo) Create(ctx context.Context, e Especie) (Especie, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.especie (codigo, nombre, usa_genetica, usa_ia, usa_diio, activo)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		e.Codigo, e.Nombre, e.UsaGenetica, e.UsaIA, e.UsaDiio, e.Activo).Scan(&e.ID)
	if isUnique(err) {
		return Especie{}, ErrConflict
	}
	return e, err
}

func (r *PgRepo) Update(ctx context.Context, e Especie) (Especie, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.especie
		SET codigo=$2, nombre=$3, usa_genetica=$4, usa_ia=$5, usa_diio=$6, activo=$7 WHERE id=$1`,
		e.ID, e.Codigo, e.Nombre, e.UsaGenetica, e.UsaIA, e.UsaDiio, e.Activo)
	if isUnique(err) {
		return Especie{}, ErrConflict
	}
	if err != nil {
		return Especie{}, err
	}
	if ct.RowsAffected() == 0 {
		return Especie{}, ErrNotFound
	}
	return e, nil
}
