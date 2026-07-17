package catalogos

import (
	"context"
	"errors"
)

var (
	ErrNotFound   = errors.New("no encontrado")
	ErrConflict   = errors.New("conflicto")
	ErrReferencia = errors.New("referencia inexistente")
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
	ListRaza(ctx context.Context, especieID int16) ([]Raza, error)
	GetRaza(ctx context.Context, id int32) (Raza, error)
	CreateRaza(ctx context.Context, r Raza) (Raza, error)
	UpdateRaza(ctx context.Context, r Raza) (Raza, error)
}

type TipoAnimalRepo interface {
	ListTipo(ctx context.Context, especieID int16) ([]TipoAnimal, error)
	GetTipo(ctx context.Context, id int32) (TipoAnimal, error)
	CreateTipo(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
	UpdateTipo(ctx context.Context, t TipoAnimal) (TipoAnimal, error)
}

type DuenoRepo interface {
	ListDueno(ctx context.Context) ([]Dueno, error)
	GetDueno(ctx context.Context, id int32) (Dueno, error)
	CreateDueno(ctx context.Context, d Dueno) (Dueno, error)
	UpdateDueno(ctx context.Context, d Dueno) (Dueno, error)
}

type EstablecimientoRepo interface {
	ListEstablecimiento(ctx context.Context) ([]Establecimiento, error)
	GetEstablecimiento(ctx context.Context, id int32) (Establecimiento, error)
	CreateEstablecimiento(ctx context.Context, e Establecimiento) (Establecimiento, error)
	UpdateEstablecimiento(ctx context.Context, e Establecimiento) (Establecimiento, error)
}

type ProductoSanitarioRepo interface {
	ListProducto(ctx context.Context) ([]ProductoSanitario, error)
	GetProducto(ctx context.Context, id int32) (ProductoSanitario, error)
	CreateProducto(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
	UpdateProducto(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error)
}
