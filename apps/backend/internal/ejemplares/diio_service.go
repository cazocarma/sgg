package ejemplares

import (
	"context"
	"fmt"
	"strings"
)

// DiioService implementa las reglas de negocio del historial de DIIO/arete
// de un ejemplar: consulta de historial, asignación del primer arete y
// cambio de arete (baja del vigente + alta del nuevo).
type DiioService struct{ repo DiioRepo }

func NewDiioService(r DiioRepo) *DiioService { return &DiioService{repo: r} }

// motivosCambioValidos son los motivos aceptados para Cambiar. "asignacion"
// queda reservado para el alta inicial vía Asignar.
var motivosCambioValidos = map[string]bool{
	"caida_arete":    true,
	"reemplazo":      true,
	"correccion_sag": true,
}

func validarDiioCompleto(d Diio) error {
	if strings.TrimSpace(d.DiioCompleto) == "" {
		return fmt.Errorf("%w: el DIIO completo es obligatorio", errValidacion)
	}
	return nil
}

// Historial retorna el historial completo de DIIO de un ejemplar, validando
// primero que el ejemplar exista.
func (s *DiioService) Historial(ctx context.Context, ejemplarID string) ([]Diio, error) {
	if _, err := s.repo.GetByID(ctx, ejemplarID); err != nil {
		return nil, err
	}
	return s.repo.ListDiio(ctx, ejemplarID)
}

// Asignar da de alta el primer DIIO vigente de un ejemplar (motivo por
// defecto "asignacion"). El repo devuelve ErrConflict si ya existe un DIIO
// vigente para el ejemplar o si el DIIO ya está vigente en otro ejemplar.
func (s *DiioService) Asignar(ctx context.Context, ejemplarID string, d Diio) (Diio, error) {
	if _, err := s.repo.GetByID(ctx, ejemplarID); err != nil {
		return Diio{}, err
	}
	if err := validarDiioCompleto(d); err != nil {
		return Diio{}, err
	}
	if d.Motivo == "" {
		d.Motivo = "asignacion"
	}
	return s.repo.Asignar(ctx, ejemplarID, d)
}

// Cambiar da de baja el DIIO vigente del ejemplar y asigna uno nuevo, en una
// transacción a cargo del repo. El motivo es obligatorio y debe ser uno de
// caida_arete | reemplazo | correccion_sag ("asignacion" queda reservado
// para Asignar).
func (s *DiioService) Cambiar(ctx context.Context, ejemplarID string, nuevo Diio) (Diio, error) {
	if _, err := s.repo.GetByID(ctx, ejemplarID); err != nil {
		return Diio{}, err
	}
	if err := validarDiioCompleto(nuevo); err != nil {
		return Diio{}, err
	}
	if !motivosCambioValidos[nuevo.Motivo] {
		return Diio{}, fmt.Errorf("%w: motivo inválido (caida_arete|reemplazo|correccion_sag)", errValidacion)
	}
	return s.repo.Cambiar(ctx, ejemplarID, nuevo)
}
