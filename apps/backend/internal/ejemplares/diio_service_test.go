package ejemplares

import (
	"context"
	"errors"
	"testing"
)

type fakeDiioRepo struct {
	ejExiste bool
	cambios  int
	asignado int
	err      error
}

func (f *fakeDiioRepo) GetByID(_ context.Context, id string) (Ejemplar, error) {
	if !f.ejExiste {
		return Ejemplar{}, ErrNotFound
	}
	return Ejemplar{ID: id}, nil
}
func (f *fakeDiioRepo) ListDiio(context.Context, string) ([]Diio, error) { return nil, nil }
func (f *fakeDiioRepo) Asignar(_ context.Context, _ string, d Diio) (Diio, error) {
	if f.err != nil {
		return Diio{}, f.err
	}
	f.asignado++
	return d, nil
}
func (f *fakeDiioRepo) Cambiar(_ context.Context, _ string, d Diio) (Diio, error) {
	if f.err != nil {
		return Diio{}, f.err
	}
	f.cambios++
	return d, nil
}

func TestDiioCambiarMotivo(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: "asignacion"}); err == nil {
		t.Fatal("esperaba rechazo de motivo 'asignacion' en cambio")
	}
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: "reemplazo"}); err != nil {
		t.Fatalf("cambio válido rechazado: %v", err)
	}
}

func TestDiioCambiarMotivoVacioRechazado(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: ""}); err == nil {
		t.Fatal("esperaba rechazo de motivo vacío en cambio")
	}
}

func TestDiioCambiarMotivosValidos(t *testing.T) {
	for _, motivo := range []string{"caida_arete", "reemplazo", "correccion_sag"} {
		svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
		if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: motivo}); err != nil {
			t.Fatalf("motivo %q debería ser válido: %v", motivo, err)
		}
	}
}

func TestDiioAsignarEjemplarInexistente(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: false})
	if _, err := svc.Asignar(context.Background(), "nope", Diio{DiioCompleto: "X"}); err == nil {
		t.Fatal("esperaba ErrNotFound por ejemplar inexistente")
	}
}

func TestDiioCambiarEjemplarInexistente(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: false})
	if _, err := svc.Cambiar(context.Background(), "nope", Diio{DiioCompleto: "X", Motivo: "reemplazo"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
	}
}

func TestDiioAsignarValidaDiioCompletoVacio(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
	if _, err := svc.Asignar(context.Background(), "e1", Diio{DiioCompleto: ""}); err == nil {
		t.Fatal("esperaba error por diio_completo vacío")
	}
}

func TestDiioAsignarMotivoPorDefecto(t *testing.T) {
	repo := &fakeDiioRepo{ejExiste: true}
	svc := NewDiioService(repo)
	d, err := svc.Asignar(context.Background(), "e1", Diio{DiioCompleto: "X"})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if d.Motivo != "asignacion" {
		t.Fatalf("esperaba motivo por defecto 'asignacion', got %q", d.Motivo)
	}
	if repo.asignado != 1 {
		t.Fatalf("esperaba 1 asignación registrada, got %d", repo.asignado)
	}
}

func TestDiioAsignarPropagaConflicto(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true, err: ErrConflict})
	if _, err := svc.Asignar(context.Background(), "e1", Diio{DiioCompleto: "X"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}

func TestDiioCambiarPropagaConflicto(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true, err: ErrConflict})
	if _, err := svc.Cambiar(context.Background(), "e1", Diio{DiioCompleto: "X", Motivo: "reemplazo"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}

func TestDiioHistorial(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: true})
	if _, err := svc.Historial(context.Background(), "e1"); err != nil {
		t.Fatalf("inesperado: %v", err)
	}
}

func TestDiioHistorialEjemplarInexistente(t *testing.T) {
	svc := NewDiioService(&fakeDiioRepo{ejExiste: false})
	if _, err := svc.Historial(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
	}
}
