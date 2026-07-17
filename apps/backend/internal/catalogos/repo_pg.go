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

func isFKViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// --- Especie ---

func (r *PgRepo) List(ctx context.Context) ([]Especie, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, codigo, nombre, usa_genetica, usa_ia, usa_diio, activo
		FROM sgg.especie ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Especie{}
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
	if isFKViolation(err) {
		return Especie{}, ErrReferencia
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
	if isFKViolation(err) {
		return Especie{}, ErrReferencia
	}
	if err != nil {
		return Especie{}, err
	}
	if ct.RowsAffected() == 0 {
		return Especie{}, ErrNotFound
	}
	return e, nil
}

// --- Raza ---

func (r *PgRepo) ListRaza(ctx context.Context, especieID int16) ([]Raza, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, especie_id, nombre, activo
		FROM sgg.raza WHERE ($1 = 0 OR especie_id = $1) ORDER BY nombre`, especieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Raza{}
	for rows.Next() {
		var x Raza
		if err := rows.Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetRaza(ctx context.Context, id int32) (Raza, error) {
	var x Raza
	err := r.pool.QueryRow(ctx, `SELECT id, especie_id, nombre, activo FROM sgg.raza WHERE id=$1`, id).
		Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Raza{}, ErrNotFound
	}
	return x, err
}

func (r *PgRepo) CreateRaza(ctx context.Context, x Raza) (Raza, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.raza (especie_id, nombre, activo)
		VALUES ($1,$2,$3) RETURNING id`, x.EspecieID, x.Nombre, x.Activo).Scan(&x.ID)
	if isUnique(err) {
		return Raza{}, ErrConflict
	}
	if isFKViolation(err) {
		return Raza{}, ErrReferencia
	}
	return x, err
}

func (r *PgRepo) UpdateRaza(ctx context.Context, x Raza) (Raza, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.raza SET especie_id=$2, nombre=$3, activo=$4 WHERE id=$1`,
		x.ID, x.EspecieID, x.Nombre, x.Activo)
	if isUnique(err) {
		return Raza{}, ErrConflict
	}
	if isFKViolation(err) {
		return Raza{}, ErrReferencia
	}
	if err != nil {
		return Raza{}, err
	}
	if ct.RowsAffected() == 0 {
		return Raza{}, ErrNotFound
	}
	return x, nil
}

// --- TipoAnimal ---

func (r *PgRepo) ListTipo(ctx context.Context, especieID int16) ([]TipoAnimal, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, especie_id, nombre, activo
		FROM sgg.tipo_animal WHERE ($1 = 0 OR especie_id = $1) ORDER BY nombre`, especieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TipoAnimal{}
	for rows.Next() {
		var x TipoAnimal
		if err := rows.Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetTipo(ctx context.Context, id int32) (TipoAnimal, error) {
	var x TipoAnimal
	err := r.pool.QueryRow(ctx, `SELECT id, especie_id, nombre, activo FROM sgg.tipo_animal WHERE id=$1`, id).
		Scan(&x.ID, &x.EspecieID, &x.Nombre, &x.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return TipoAnimal{}, ErrNotFound
	}
	return x, err
}

func (r *PgRepo) CreateTipo(ctx context.Context, x TipoAnimal) (TipoAnimal, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.tipo_animal (especie_id, nombre, activo)
		VALUES ($1,$2,$3) RETURNING id`, x.EspecieID, x.Nombre, x.Activo).Scan(&x.ID)
	if isUnique(err) {
		return TipoAnimal{}, ErrConflict
	}
	if isFKViolation(err) {
		return TipoAnimal{}, ErrReferencia
	}
	return x, err
}

func (r *PgRepo) UpdateTipo(ctx context.Context, x TipoAnimal) (TipoAnimal, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.tipo_animal SET especie_id=$2, nombre=$3, activo=$4 WHERE id=$1`,
		x.ID, x.EspecieID, x.Nombre, x.Activo)
	if isUnique(err) {
		return TipoAnimal{}, ErrConflict
	}
	if isFKViolation(err) {
		return TipoAnimal{}, ErrReferencia
	}
	if err != nil {
		return TipoAnimal{}, err
	}
	if ct.RowsAffected() == 0 {
		return TipoAnimal{}, ErrNotFound
	}
	return x, nil
}

// --- Dueno ---

func (r *PgRepo) ListDueno(ctx context.Context) ([]Dueno, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, nombre, activo FROM sgg.dueno ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dueno{}
	for rows.Next() {
		var d Dueno
		if err := rows.Scan(&d.ID, &d.Nombre, &d.Activo); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetDueno(ctx context.Context, id int32) (Dueno, error) {
	var d Dueno
	err := r.pool.QueryRow(ctx, `SELECT id, nombre, activo FROM sgg.dueno WHERE id=$1`, id).
		Scan(&d.ID, &d.Nombre, &d.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Dueno{}, ErrNotFound
	}
	return d, err
}

func (r *PgRepo) CreateDueno(ctx context.Context, d Dueno) (Dueno, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.dueno (nombre, activo) VALUES ($1,$2) RETURNING id`,
		d.Nombre, d.Activo).Scan(&d.ID)
	if isUnique(err) {
		return Dueno{}, ErrConflict
	}
	if isFKViolation(err) {
		return Dueno{}, ErrReferencia
	}
	return d, err
}

func (r *PgRepo) UpdateDueno(ctx context.Context, d Dueno) (Dueno, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.dueno SET nombre=$2, activo=$3 WHERE id=$1`,
		d.ID, d.Nombre, d.Activo)
	if isUnique(err) {
		return Dueno{}, ErrConflict
	}
	if isFKViolation(err) {
		return Dueno{}, ErrReferencia
	}
	if err != nil {
		return Dueno{}, err
	}
	if ct.RowsAffected() == 0 {
		return Dueno{}, ErrNotFound
	}
	return d, nil
}

// --- Establecimiento ---

func (r *PgRepo) ListEstablecimiento(ctx context.Context) ([]Establecimiento, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, nombre, rol_sag, activo FROM sgg.establecimiento ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Establecimiento{}
	for rows.Next() {
		var e Establecimiento
		var rolSag *string
		if err := rows.Scan(&e.ID, &e.Nombre, &rolSag, &e.Activo); err != nil {
			return nil, err
		}
		if rolSag != nil {
			e.RolSag = *rolSag
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetEstablecimiento(ctx context.Context, id int32) (Establecimiento, error) {
	var e Establecimiento
	var rolSag *string
	err := r.pool.QueryRow(ctx, `SELECT id, nombre, rol_sag, activo FROM sgg.establecimiento WHERE id=$1`, id).
		Scan(&e.ID, &e.Nombre, &rolSag, &e.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Establecimiento{}, ErrNotFound
	}
	if rolSag != nil {
		e.RolSag = *rolSag
	}
	return e, err
}

func (r *PgRepo) CreateEstablecimiento(ctx context.Context, e Establecimiento) (Establecimiento, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.establecimiento (nombre, rol_sag, activo)
		VALUES ($1,$2,$3) RETURNING id`, e.Nombre, e.RolSag, e.Activo).Scan(&e.ID)
	if isUnique(err) {
		return Establecimiento{}, ErrConflict
	}
	if isFKViolation(err) {
		return Establecimiento{}, ErrReferencia
	}
	return e, err
}

func (r *PgRepo) UpdateEstablecimiento(ctx context.Context, e Establecimiento) (Establecimiento, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.establecimiento SET nombre=$2, rol_sag=$3, activo=$4 WHERE id=$1`,
		e.ID, e.Nombre, e.RolSag, e.Activo)
	if isUnique(err) {
		return Establecimiento{}, ErrConflict
	}
	if isFKViolation(err) {
		return Establecimiento{}, ErrReferencia
	}
	if err != nil {
		return Establecimiento{}, err
	}
	if ct.RowsAffected() == 0 {
		return Establecimiento{}, ErrNotFound
	}
	return e, nil
}

// --- ProductoSanitario ---

func (r *PgRepo) ListProducto(ctx context.Context) ([]ProductoSanitario, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, nombre, tipo, activo FROM sgg.producto_sanitario ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProductoSanitario{}
	for rows.Next() {
		var p ProductoSanitario
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Tipo, &p.Activo); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PgRepo) GetProducto(ctx context.Context, id int32) (ProductoSanitario, error) {
	var p ProductoSanitario
	err := r.pool.QueryRow(ctx, `SELECT id, nombre, tipo, activo FROM sgg.producto_sanitario WHERE id=$1`, id).
		Scan(&p.ID, &p.Nombre, &p.Tipo, &p.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProductoSanitario{}, ErrNotFound
	}
	return p, err
}

func (r *PgRepo) CreateProducto(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.producto_sanitario (nombre, tipo, activo)
		VALUES ($1,$2,$3) RETURNING id`, p.Nombre, p.Tipo, p.Activo).Scan(&p.ID)
	if isUnique(err) {
		return ProductoSanitario{}, ErrConflict
	}
	if isFKViolation(err) {
		return ProductoSanitario{}, ErrReferencia
	}
	return p, err
}

func (r *PgRepo) UpdateProducto(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.producto_sanitario SET nombre=$2, tipo=$3, activo=$4 WHERE id=$1`,
		p.ID, p.Nombre, p.Tipo, p.Activo)
	if isUnique(err) {
		return ProductoSanitario{}, ErrConflict
	}
	if isFKViolation(err) {
		return ProductoSanitario{}, ErrReferencia
	}
	if err != nil {
		return ProductoSanitario{}, err
	}
	if ct.RowsAffected() == 0 {
		return ProductoSanitario{}, ErrNotFound
	}
	return p, nil
}
