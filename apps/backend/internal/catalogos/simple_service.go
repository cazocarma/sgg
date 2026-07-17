package catalogos

import (
	"context"
	"fmt"
	"strings"
)

var tiposProducto = map[string]bool{"vacuna": true, "antiparasitario": true, "medicamento": true, "otro": true}

// --- Dueno ---

type DuenoService struct{ repo DuenoRepo }

func NewDuenoService(r DuenoRepo) *DuenoService                   { return &DuenoService{repo: r} }
func (s *DuenoService) List(ctx context.Context) ([]Dueno, error) { return s.repo.ListDueno(ctx) }
func (s *DuenoService) Get(ctx context.Context, id int32) (Dueno, error) {
	return s.repo.GetDueno(ctx, id)
}
func (s *DuenoService) Create(ctx context.Context, d Dueno) (Dueno, error) {
	if strings.TrimSpace(d.Nombre) == "" {
		return Dueno{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	d.Activo = true
	return s.repo.CreateDueno(ctx, d)
}
func (s *DuenoService) Update(ctx context.Context, d Dueno) (Dueno, error) {
	if strings.TrimSpace(d.Nombre) == "" {
		return Dueno{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return s.repo.UpdateDueno(ctx, d)
}

// --- Establecimiento ---

type EstablecimientoService struct{ repo EstablecimientoRepo }

func NewEstablecimientoService(r EstablecimientoRepo) *EstablecimientoService {
	return &EstablecimientoService{repo: r}
}
func (s *EstablecimientoService) List(ctx context.Context) ([]Establecimiento, error) {
	return s.repo.ListEstablecimiento(ctx)
}
func (s *EstablecimientoService) Get(ctx context.Context, id int32) (Establecimiento, error) {
	return s.repo.GetEstablecimiento(ctx, id)
}
func (s *EstablecimientoService) Create(ctx context.Context, e Establecimiento) (Establecimiento, error) {
	if strings.TrimSpace(e.Nombre) == "" {
		return Establecimiento{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	e.Activo = true
	return s.repo.CreateEstablecimiento(ctx, e)
}
func (s *EstablecimientoService) Update(ctx context.Context, e Establecimiento) (Establecimiento, error) {
	if strings.TrimSpace(e.Nombre) == "" {
		return Establecimiento{}, fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return s.repo.UpdateEstablecimiento(ctx, e)
}

// --- ProductoSanitario ---

type ProductoSanitarioService struct{ repo ProductoSanitarioRepo }

func NewProductoSanitarioService(r ProductoSanitarioRepo) *ProductoSanitarioService {
	return &ProductoSanitarioService{repo: r}
}
func (s *ProductoSanitarioService) List(ctx context.Context) ([]ProductoSanitario, error) {
	return s.repo.ListProducto(ctx)
}
func (s *ProductoSanitarioService) Get(ctx context.Context, id int32) (ProductoSanitario, error) {
	return s.repo.GetProducto(ctx, id)
}

func validarProducto(p ProductoSanitario) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	if !tiposProducto[p.Tipo] {
		return fmt.Errorf("%w: tipo inválido (vacuna|antiparasitario|medicamento|otro)", errValidacion)
	}
	return nil
}

func (s *ProductoSanitarioService) Create(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error) {
	if err := validarProducto(p); err != nil {
		return ProductoSanitario{}, err
	}
	p.Activo = true
	return s.repo.CreateProducto(ctx, p)
}
func (s *ProductoSanitarioService) Update(ctx context.Context, p ProductoSanitario) (ProductoSanitario, error) {
	if err := validarProducto(p); err != nil {
		return ProductoSanitario{}, err
	}
	return s.repo.UpdateProducto(ctx, p)
}
