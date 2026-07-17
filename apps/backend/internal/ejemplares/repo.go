package ejemplares

import (
	"context"
	"errors"

	"sgg-backend/internal/httpx"
)

var (
	ErrNotFound = errors.New("no encontrado")
	ErrConflict = errors.New("conflicto")
)

var errValidacion = errors.New("validación")

// IsValidacion expone el error de validación para el mapeo HTTP.
func IsValidacion(err error) bool { return errors.Is(err, errValidacion) }

// Repo abstrae la persistencia de Ejemplar.
type Repo interface {
	Create(ctx context.Context, e Ejemplar) (Ejemplar, error)
	Update(ctx context.Context, e Ejemplar) (Ejemplar, error)
	GetByID(ctx context.Context, id string) (Ejemplar, error)
	List(ctx context.Context, f Filtro, p httpx.Page) ([]Ejemplar, int, error)
}
