package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type EspecieService struct{ repo EspecieRepo }

func NewEspecieService(r EspecieRepo) *EspecieService { return &EspecieService{repo: r} }

func (s *EspecieService) List(ctx context.Context) ([]Especie, error) { return s.repo.List(ctx) }

func (s *EspecieService) Get(ctx context.Context, id int16) (Especie, error) {
	return s.repo.Get(ctx, id)
}

func validarEspecie(e Especie) error {
	if strings.TrimSpace(e.Codigo) == "" {
		return fmt.Errorf("%w: el código es obligatorio", errValidacion)
	}
	if strings.TrimSpace(e.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *EspecieService) Create(ctx context.Context, e Especie) (Especie, error) {
	if err := validarEspecie(e); err != nil {
		return Especie{}, err
	}
	e.Activo = true
	return s.repo.Create(ctx, e)
}

func (s *EspecieService) Update(ctx context.Context, e Especie) (Especie, error) {
	if err := validarEspecie(e); err != nil {
		return Especie{}, err
	}
	return s.repo.Update(ctx, e)
}
