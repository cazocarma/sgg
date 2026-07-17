package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type RazaService struct{ repo RazaRepo }

func NewRazaService(r RazaRepo) *RazaService { return &RazaService{repo: r} }

func (s *RazaService) List(ctx context.Context, especieID int16) ([]Raza, error) {
	return s.repo.ListRaza(ctx, especieID)
}
func (s *RazaService) Get(ctx context.Context, id int32) (Raza, error) {
	return s.repo.GetRaza(ctx, id)
}

func validarRaza(r Raza) error {
	if r.EspecieID <= 0 {
		return fmt.Errorf("%w: especie_id es obligatorio", errValidacion)
	}
	if strings.TrimSpace(r.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *RazaService) Create(ctx context.Context, r Raza) (Raza, error) {
	if err := validarRaza(r); err != nil {
		return Raza{}, err
	}
	r.Activo = true
	return s.repo.CreateRaza(ctx, r)
}
func (s *RazaService) Update(ctx context.Context, r Raza) (Raza, error) {
	if err := validarRaza(r); err != nil {
		return Raza{}, err
	}
	return s.repo.UpdateRaza(ctx, r)
}
