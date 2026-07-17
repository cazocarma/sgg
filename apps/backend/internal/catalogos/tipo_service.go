package catalogos

import (
	"context"
	"fmt"
	"strings"
)

type TipoAnimalService struct{ repo TipoAnimalRepo }

func NewTipoAnimalService(r TipoAnimalRepo) *TipoAnimalService { return &TipoAnimalService{repo: r} }

func (s *TipoAnimalService) List(ctx context.Context, especieID int16) ([]TipoAnimal, error) {
	return s.repo.ListTipo(ctx, especieID)
}
func (s *TipoAnimalService) Get(ctx context.Context, id int32) (TipoAnimal, error) {
	return s.repo.GetTipo(ctx, id)
}

func validarTipo(t TipoAnimal) error {
	if t.EspecieID <= 0 {
		return fmt.Errorf("%w: especie_id es obligatorio", errValidacion)
	}
	if strings.TrimSpace(t.Nombre) == "" {
		return fmt.Errorf("%w: el nombre es obligatorio", errValidacion)
	}
	return nil
}

func (s *TipoAnimalService) Create(ctx context.Context, t TipoAnimal) (TipoAnimal, error) {
	if err := validarTipo(t); err != nil {
		return TipoAnimal{}, err
	}
	t.Activo = true
	return s.repo.CreateTipo(ctx, t)
}
func (s *TipoAnimalService) Update(ctx context.Context, t TipoAnimal) (TipoAnimal, error) {
	if err := validarTipo(t); err != nil {
		return TipoAnimal{}, err
	}
	return s.repo.UpdateTipo(ctx, t)
}
