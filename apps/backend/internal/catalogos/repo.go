package catalogos

import (
	"context"
	"errors"
)

var (
	ErrNotFound = errors.New("no encontrado")
	ErrConflict = errors.New("conflicto")
)

var errValidacion = errors.New("validación")

// IsValidacion expone el error de validación para el mapeo HTTP.
func IsValidacion(err error) bool { return errors.Is(err, errValidacion) }

type EspecieRepo interface {
	List(ctx context.Context) ([]Especie, error)
	Get(ctx context.Context, id int16) (Especie, error)
	Create(ctx context.Context, e Especie) (Especie, error)
	Update(ctx context.Context, e Especie) (Especie, error)
}

type RazaRepo interface {
	List(ctx context.Context, especieID int16) ([]Raza, error)
	Get(ctx context.Context, id int32) (Raza, error)
	Create(ctx context.Context, r Raza) (Raza, error)
	Update(ctx context.Context, r Raza) (Raza, error)
}

type TipoAnimalRepo interface {
	List(ctx context.Context, especieID int16) ([]TipoAnimal, error)
	Get(ctx context.Context, id int32) (TipoAnimal, error)
	Create(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
	Update(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
}

type DuenoRepo interface {
	List(ctx context.Context) ([]Dueno, error)
	Get(ctx context.Context, id int32) (Dueno, error)
	Create(ctx context.Context, d Dueno) (Dueno, error)
	Update(ctx context.Context, d Dueno) (Dueno, error)
}

type EstablecimientoRepo interface {
	List(ctx context.Context) ([]Establecimiento, error)
	Get(ctx context.Context, id int32) (Establecimiento, error)
	Create(ctx context.Context, e Establecimiento) (Establecimiento, error)
	Update(ctx context.Context, e Establecimiento) (Establecimiento, error)
}

type ProductoSanitarioRepo interface {
	List(ctx context.Context) ([]ProductoSanitario, error)
	Get(ctx context.Context, id int32) (ProductoSanitario, error)
	Create(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
	Update(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
}
