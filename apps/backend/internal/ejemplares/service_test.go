package ejemplares

import (
	"context"
	"errors"
	"testing"

	"sgg-backend/internal/httpx"
)

type fakeRepo struct {
	created Ejemplar
	err     error
}

func (f *fakeRepo) Create(_ context.Context, e Ejemplar) (Ejemplar, error) {
	if f.err != nil {
		return Ejemplar{}, f.err
	}
	e.ID = "00000000-0000-0000-0000-000000000001"
	f.created = e
	return e, nil
}
func (f *fakeRepo) Update(_ context.Context, e Ejemplar) (Ejemplar, error) { return e, f.err }
func (f *fakeRepo) GetByID(_ context.Context, id string) (Ejemplar, error) {
	return Ejemplar{ID: id}, f.err
}
func (f *fakeRepo) List(context.Context, Filtro, httpx.Page) ([]Ejemplar, int, error) {
	return nil, 0, f.err
}

func TestCrearValidaciones(t *testing.T) {
	svc := NewService(&fakeRepo{})
	if _, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "", EspecieID: 1, Sexo: "hembra"}); err == nil {
		t.Fatal("esperaba error por codigo_interno vacío")
	}
	if _, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "x"}); err == nil {
		t.Fatal("esperaba error por sexo inválido")
	}
	if _, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 0, Sexo: "hembra"}); err == nil {
		t.Fatal("esperaba error por especie_id inválido")
	}
	e, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra"})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.Estado != "activo" || e.ID == "" {
		t.Fatalf("alta inválida: %+v", e)
	}
}

func TestCrearConflicto(t *testing.T) {
	svc := NewService(&fakeRepo{err: ErrConflict})
	_, err := svc.Crear(context.Background(), Ejemplar{CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}

func TestActualizarValidaciones(t *testing.T) {
	svc := NewService(&fakeRepo{})
	if _, err := svc.Actualizar(context.Background(), Ejemplar{ID: "1", CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra", Estado: "no-existe"}); err == nil {
		t.Fatal("esperaba error por estado inválido")
	}
	e, err := svc.Actualizar(context.Background(), Ejemplar{ID: "1", CodigoInterno: "V1", EspecieID: 1, Sexo: "macho", Estado: "vendido"})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.Estado != "vendido" {
		t.Fatalf("actualización inválida: %+v", e)
	}
}

func TestObtenerYListar(t *testing.T) {
	svc := NewService(&fakeRepo{})
	e, err := svc.Obtener(context.Background(), "abc")
	if err != nil || e.ID != "abc" {
		t.Fatalf("obtener inválido: %+v %v", e, err)
	}
	if _, _, err := svc.Listar(context.Background(), Filtro{}, httpx.Page{Limit: 50}); err != nil {
		t.Fatalf("listar inesperado: %v", err)
	}
}
