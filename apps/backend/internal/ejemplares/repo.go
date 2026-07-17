package ejemplares

import (
	"context"
	"errors"

	"sgg-backend/internal/httpx"
)

var (
	ErrNotFound   = errors.New("no encontrado")
	ErrConflict   = errors.New("conflicto")
	ErrReferencia = errors.New("referencia inexistente")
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

// SagRepo abstrae la persistencia del bloque SAG 1:1 de un ejemplar. Es la
// dependencia mínima que necesita SagService (ISP: no exige Create/Update/List,
// que SagService no usa) y permite un fake liviano en los tests del service.
type SagRepo interface {
	GetByID(ctx context.Context, id string) (Ejemplar, error)
	GetSag(ctx context.Context, ejemplarID string) (*EjemplarSag, error)
	UpsertSag(ctx context.Context, ejemplarID string, s EjemplarSag) error
}

// DiioRepo abstrae la persistencia del historial de DIIO/arete de un ejemplar.
// Es la dependencia mínima que necesita DiioService (ISP) y permite un fake
// liviano en los tests del service.
type DiioRepo interface {
	GetByID(ctx context.Context, id string) (Ejemplar, error)
	ListDiio(ctx context.Context, ejemplarID string) ([]Diio, error)
	Asignar(ctx context.Context, ejemplarID string, d Diio) (Diio, error)
	Cambiar(ctx context.Context, ejemplarID string, nuevo Diio) (Diio, error)
}
