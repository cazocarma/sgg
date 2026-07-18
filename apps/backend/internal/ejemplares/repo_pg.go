package ejemplares

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sgg-backend/internal/httpx"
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

const ejemplarColumns = `id, codigo_interno, especie_id, raza_id, tipo_id, sexo, fecha_nacimiento,
	estado, estado_reproductivo, dueno_id, establecimiento_id, madre_id, padre_id, observaciones,
	creado_en, actualizado_en`

func scanEjemplar(row pgx.Row) (Ejemplar, error) {
	var e Ejemplar
	err := row.Scan(
		&e.ID, &e.CodigoInterno, &e.EspecieID, &e.RazaID, &e.TipoID, &e.Sexo, &e.FechaNacimiento,
		&e.Estado, &e.EstadoReproductivo, &e.DuenoID, &e.EstablecimientoID, &e.MadreID, &e.PadreID,
		&e.Observaciones, &e.CreadoEn, &e.ActualizadoEn,
	)
	return e, err
}

func (r *PgRepo) Create(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.ejemplar
		(codigo_interno, especie_id, raza_id, tipo_id, sexo, fecha_nacimiento, estado,
		 estado_reproductivo, dueno_id, establecimiento_id, madre_id, padre_id, observaciones)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, creado_en, actualizado_en`,
		e.CodigoInterno, e.EspecieID, e.RazaID, e.TipoID, e.Sexo, e.FechaNacimiento, e.Estado,
		e.EstadoReproductivo, e.DuenoID, e.EstablecimientoID, e.MadreID, e.PadreID, e.Observaciones,
	).Scan(&e.ID, &e.CreadoEn, &e.ActualizadoEn)
	if isUnique(err) {
		return Ejemplar{}, ErrConflict
	}
	if isFKViolation(err) {
		return Ejemplar{}, ErrReferencia
	}
	if err != nil {
		return Ejemplar{}, err
	}
	return e, nil
}

func (r *PgRepo) Update(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	ct, err := r.pool.Exec(ctx, `UPDATE sgg.ejemplar SET
		codigo_interno=$2, especie_id=$3, raza_id=$4, tipo_id=$5, sexo=$6, fecha_nacimiento=$7,
		estado=$8, estado_reproductivo=$9, dueno_id=$10, establecimiento_id=$11, madre_id=$12,
		padre_id=$13, observaciones=$14, actualizado_en=now()
		WHERE id=$1`,
		e.ID, e.CodigoInterno, e.EspecieID, e.RazaID, e.TipoID, e.Sexo, e.FechaNacimiento,
		e.Estado, e.EstadoReproductivo, e.DuenoID, e.EstablecimientoID, e.MadreID, e.PadreID,
		e.Observaciones,
	)
	if isUnique(err) {
		return Ejemplar{}, ErrConflict
	}
	if isFKViolation(err) {
		return Ejemplar{}, ErrReferencia
	}
	if err != nil {
		return Ejemplar{}, err
	}
	if ct.RowsAffected() == 0 {
		return Ejemplar{}, ErrNotFound
	}
	return r.GetByID(ctx, e.ID)
}

func (r *PgRepo) GetByID(ctx context.Context, id string) (Ejemplar, error) {
	e, err := scanEjemplar(r.pool.QueryRow(ctx, `SELECT `+ejemplarColumns+`
		FROM sgg.ejemplar WHERE id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Ejemplar{}, ErrNotFound
	}
	return e, err
}

// buildWhere arma la cláusula WHERE dinámica a partir del Filtro, parametrizando
// todos los valores (nunca concatena entrada de usuario directamente en el SQL).
func buildWhere(f Filtro) (string, []any) {
	var conds []string
	var args []any
	next := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.EspecieID != nil {
		conds = append(conds, "e.especie_id = "+next(*f.EspecieID))
	}
	if f.RazaID != nil {
		conds = append(conds, "e.raza_id = "+next(*f.RazaID))
	}
	if f.DuenoID != nil {
		conds = append(conds, "e.dueno_id = "+next(*f.DuenoID))
	}
	if f.Estado != nil {
		conds = append(conds, "e.estado = "+next(*f.Estado))
	}
	if f.EstadoReproductivo != nil {
		conds = append(conds, "e.estado_reproductivo = "+next(*f.EstadoReproductivo))
	}
	if f.EstablecimientoID != nil {
		conds = append(conds, "e.establecimiento_id = "+next(*f.EstablecimientoID))
	}
	if f.ConDiio != nil {
		exists := `EXISTS (SELECT 1 FROM sgg.ejemplar_diio d
			WHERE d.ejemplar_id = e.id AND d.fecha_baja IS NULL)`
		if *f.ConDiio {
			conds = append(conds, exists)
		} else {
			conds = append(conds, "NOT "+exists)
		}
	}
	if strings.TrimSpace(f.Buscar) != "" {
		ph := next("%" + f.Buscar + "%")
		conds = append(conds, fmt.Sprintf(`(e.codigo_interno ILIKE %[1]s OR EXISTS (
			SELECT 1 FROM sgg.ejemplar_diio d2
			WHERE d2.ejemplar_id = e.id AND d2.fecha_baja IS NULL AND d2.diio_completo ILIKE %[1]s
		))`, ph))
	}

	if len(conds) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conds, " AND "), args
}

func (r *PgRepo) List(ctx context.Context, f Filtro, p httpx.Page) ([]Ejemplar, int, error) {
	where, args := buildWhere(f)

	limit := p.Limit
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, p.Offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	query := fmt.Sprintf(`SELECT %s, COUNT(*) OVER() AS total
		FROM sgg.ejemplar e
		%s
		ORDER BY e.creado_en DESC, e.id
		LIMIT $%d OFFSET $%d`, ejemplarColumnsAliased, where, limitIdx, offsetIdx)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []Ejemplar{}
	total := 0
	for rows.Next() {
		var e Ejemplar
		if err := rows.Scan(
			&e.ID, &e.CodigoInterno, &e.EspecieID, &e.RazaID, &e.TipoID, &e.Sexo, &e.FechaNacimiento,
			&e.Estado, &e.EstadoReproductivo, &e.DuenoID, &e.EstablecimientoID, &e.MadreID, &e.PadreID,
			&e.Observaciones, &e.CreadoEn, &e.ActualizadoEn, &total,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

const ejemplarColumnsAliased = `e.id, e.codigo_interno, e.especie_id, e.raza_id, e.tipo_id, e.sexo, e.fecha_nacimiento,
	e.estado, e.estado_reproductivo, e.dueno_id, e.establecimiento_id, e.madre_id, e.padre_id, e.observaciones,
	e.creado_en, e.actualizado_en`

const ejemplarSagColumns = `pabco, categoria, establecimiento_nacimiento_id, historial_anabolicos,
	existe_en_sag, notas`

// GetSag retorna los datos SAG de un ejemplar, o nil (sin error) si no existe fila.
func (r *PgRepo) GetSag(ctx context.Context, ejemplarID string) (*EjemplarSag, error) {
	var s EjemplarSag
	err := r.pool.QueryRow(ctx, `SELECT `+ejemplarSagColumns+`
		FROM sgg.ejemplar_sag WHERE ejemplar_id=$1`, ejemplarID).Scan(
		&s.PABCO, &s.Categoria, &s.EstablecimientoNacimientoID, &s.HistorialAnabolicos,
		&s.ExisteEnSag, &s.Notas,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

const diioColumns = `id, diio_completo, diio_sag, diio_formateado, fecha_asignacion, fecha_baja,
	motivo, observaciones`

func scanDiio(row pgx.Row) (Diio, error) {
	var d Diio
	err := row.Scan(
		&d.ID, &d.DiioCompleto, &d.DiioSag, &d.DiioFormateado, &d.FechaAsignacion, &d.FechaBaja,
		&d.Motivo, &d.Observaciones,
	)
	return d, err
}

// ListDiio retorna el historial de DIIO de un ejemplar, más recientes primero.
func (r *PgRepo) ListDiio(ctx context.Context, ejemplarID string) ([]Diio, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+diioColumns+`
		FROM sgg.ejemplar_diio WHERE ejemplar_id=$1
		ORDER BY fecha_asignacion DESC, id DESC`, ejemplarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Diio{}
	for rows.Next() {
		d, err := scanDiio(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Asignar inserta el primer DIIO vigente de un ejemplar. El índice único
// parcial ux_diio_vigente_por_ejemplar hace que un segundo intento de
// asignación (ya hay uno vigente) o un DIIO duplicado entre vigentes
// (ux_diio_completo_vigente) resulten en ErrConflict.
func (r *PgRepo) Asignar(ctx context.Context, ejemplarID string, d Diio) (Diio, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO sgg.ejemplar_diio
		(ejemplar_id, diio_completo, diio_sag, diio_formateado, motivo, observaciones)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, fecha_asignacion`,
		ejemplarID, d.DiioCompleto, d.DiioSag, d.DiioFormateado, d.Motivo, d.Observaciones,
	).Scan(&d.ID, &d.FechaAsignacion)
	if isUnique(err) {
		return Diio{}, ErrConflict
	}
	if err != nil {
		return Diio{}, err
	}
	return d, nil
}

// Cambiar da de baja el DIIO vigente del ejemplar (si existe) y da de alta el
// nuevo, en una única transacción: si el INSERT falla (p. ej. DIIO duplicado
// entre vigentes), la baja del anterior se revierte.
func (r *PgRepo) Cambiar(ctx context.Context, ejemplarID string, nuevo Diio) (Diio, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Diio{}, err
	}
	defer tx.Rollback(ctx) // no-op si ya hubo Commit

	if _, err := tx.Exec(ctx, `UPDATE sgg.ejemplar_diio
		SET fecha_baja = current_date
		WHERE ejemplar_id=$1 AND fecha_baja IS NULL`, ejemplarID); err != nil {
		return Diio{}, err
	}

	err = tx.QueryRow(ctx, `INSERT INTO sgg.ejemplar_diio
		(ejemplar_id, diio_completo, diio_sag, diio_formateado, motivo, observaciones)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, fecha_asignacion`,
		ejemplarID, nuevo.DiioCompleto, nuevo.DiioSag, nuevo.DiioFormateado, nuevo.Motivo, nuevo.Observaciones,
	).Scan(&nuevo.ID, &nuevo.FechaAsignacion)
	if isUnique(err) {
		return Diio{}, ErrConflict
	}
	if err != nil {
		return Diio{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Diio{}, err
	}
	return nuevo, nil
}

// padres retorna madre_id/padre_id/codigo_interno de un ejemplar, usado por
// GenealogiaService para armar el árbol ascendente sin traer la fila entera.
func (r *PgRepo) padres(ctx context.Context, id string) (madreID, padreID *string, codigo string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT madre_id, padre_id, codigo_interno
		FROM sgg.ejemplar WHERE id=$1`, id).Scan(&madreID, &padreID, &codigo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, "", ErrNotFound
	}
	return madreID, padreID, codigo, err
}

// UpsertSag crea o reemplaza los datos SAG de un ejemplar.
func (r *PgRepo) UpsertSag(ctx context.Context, ejemplarID string, s EjemplarSag) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO sgg.ejemplar_sag
		(ejemplar_id, pabco, categoria, establecimiento_nacimiento_id, historial_anabolicos, existe_en_sag, notas)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (ejemplar_id) DO UPDATE SET
			pabco = EXCLUDED.pabco,
			categoria = EXCLUDED.categoria,
			establecimiento_nacimiento_id = EXCLUDED.establecimiento_nacimiento_id,
			historial_anabolicos = EXCLUDED.historial_anabolicos,
			existe_en_sag = EXCLUDED.existe_en_sag,
			notas = EXCLUDED.notas`,
		ejemplarID, s.PABCO, s.Categoria, s.EstablecimientoNacimientoID,
		s.HistorialAnabolicos, s.ExisteEnSag, s.Notas,
	)
	return err
}
