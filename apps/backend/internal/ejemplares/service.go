package ejemplares

import (
	"context"
	"fmt"
	"strings"

	"sgg-backend/internal/httpx"
)

// Service implementa las reglas de negocio de alta/edición/ficha de Ejemplar.
type Service struct{ repo Repo }

func NewService(r Repo) *Service { return &Service{repo: r} }

var sexosValidos = map[string]bool{"hembra": true, "macho": true}
var estadosValidos = map[string]bool{"activo": true, "vendido": true, "muerto": true}
var estadosReproductivosValidos = map[string]bool{"vacia": true, "prenada": true, "lactancia": true, "parida": true}

func (s *Service) validar(e Ejemplar) error {
	if strings.TrimSpace(e.CodigoInterno) == "" {
		return fmt.Errorf("%w: el código interno es obligatorio", errValidacion)
	}
	if e.EspecieID <= 0 {
		return fmt.Errorf("%w: la especie es obligatoria", errValidacion)
	}
	if !sexosValidos[e.Sexo] {
		return fmt.Errorf("%w: sexo inválido (hembra|macho)", errValidacion)
	}
	if !estadosValidos[e.Estado] {
		return fmt.Errorf("%w: estado inválido", errValidacion)
	}
	if e.EstadoReproductivo != nil && !estadosReproductivosValidos[*e.EstadoReproductivo] {
		return fmt.Errorf("%w: estado reproductivo inválido (vacia|prenada|lactancia|parida)", errValidacion)
	}
	return nil
}

// Crear da de alta un ejemplar; asigna estado="activo" por defecto.
func (s *Service) Crear(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	if e.Estado == "" {
		e.Estado = "activo"
	}
	if err := s.validar(e); err != nil {
		return Ejemplar{}, err
	}
	return s.repo.Create(ctx, e)
}

// Actualizar edita un ejemplar existente.
func (s *Service) Actualizar(ctx context.Context, e Ejemplar) (Ejemplar, error) {
	if err := s.validar(e); err != nil {
		return Ejemplar{}, err
	}
	return s.repo.Update(ctx, e)
}

// Obtener retorna la ficha de un ejemplar por id.
func (s *Service) Obtener(ctx context.Context, id string) (Ejemplar, error) {
	return s.repo.GetByID(ctx, id)
}

// Listar retorna ejemplares paginados según el filtro.
func (s *Service) Listar(ctx context.Context, f Filtro, p httpx.Page) ([]Ejemplar, int, error) {
	return s.repo.List(ctx, f, p)
}

// SagService implementa las reglas de negocio del bloque SAG 1:1 de un ejemplar.
type SagService struct{ repo SagRepo }

func NewSagService(r SagRepo) *SagService { return &SagService{repo: r} }

// ObtenerSag retorna los datos SAG de un ejemplar existente; el resultado es
// nil (sin error) si el ejemplar existe pero todavía no tiene fila SAG cargada.
func (s *SagService) ObtenerSag(ctx context.Context, ejemplarID string) (*EjemplarSag, error) {
	if _, err := s.repo.GetByID(ctx, ejemplarID); err != nil {
		return nil, err
	}
	return s.repo.GetSag(ctx, ejemplarID)
}

// GuardarSag crea o actualiza los datos SAG de un ejemplar, validando primero
// que el ejemplar exista.
func (s *SagService) GuardarSag(ctx context.Context, ejemplarID string, sag EjemplarSag) error {
	if _, err := s.repo.GetByID(ctx, ejemplarID); err != nil {
		return err
	}
	return s.repo.UpsertSag(ctx, ejemplarID, sag)
}

// EnsamblarFicha combina los datos base de un ejemplar con su bloque SAG
// (Task 8) y su historial de DIIO (Task 9) en una Ficha, marcando como
// DiioVigente la fila del historial cuya FechaBaja es nil (a lo sumo una).
// sag puede ser nil (el ejemplar todavía no tiene fila SAG cargada).
func EnsamblarFicha(e Ejemplar, sag *EjemplarSag, diios []Diio) Ficha {
	f := Ficha{Ejemplar: e, Sag: sag, Diios: diios}
	for i := range diios {
		if diios[i].FechaBaja == nil {
			f.DiioVigente = &diios[i]
			break
		}
	}
	return f
}
