package ejemplares

import (
	"context"
	"errors"
	"testing"
	"time"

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

func TestCrearValidaEstadoReproductivo(t *testing.T) {
	svc := NewService(&fakeRepo{})

	invalido := "no-existe"
	if _, err := svc.Crear(context.Background(), Ejemplar{
		CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra", EstadoReproductivo: &invalido,
	}); err == nil {
		t.Fatal("esperaba error por estado_reproductivo inválido")
	}

	valido := "prenada"
	e, err := svc.Crear(context.Background(), Ejemplar{
		CodigoInterno: "V1", EspecieID: 1, Sexo: "hembra", EstadoReproductivo: &valido,
	})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.EstadoReproductivo == nil || *e.EstadoReproductivo != "prenada" {
		t.Fatalf("esperaba conservar estado_reproductivo=prenada, got %+v", e.EstadoReproductivo)
	}
}

type fakeSagRepo struct {
	ejemplarExiste bool
	getByIDErr     error
	sagErr         error
	savedID        string
	saved          EjemplarSag
}

func (f *fakeSagRepo) GetByID(_ context.Context, id string) (Ejemplar, error) {
	if f.getByIDErr != nil {
		return Ejemplar{}, f.getByIDErr
	}
	if !f.ejemplarExiste {
		return Ejemplar{}, ErrNotFound
	}
	return Ejemplar{ID: id}, nil
}
func (f *fakeSagRepo) GetSag(_ context.Context, _ string) (*EjemplarSag, error) {
	return nil, f.sagErr
}
func (f *fakeSagRepo) UpsertSag(_ context.Context, ejemplarID string, s EjemplarSag) error {
	f.savedID = ejemplarID
	f.saved = s
	return f.sagErr
}

func TestGuardarSagEjemplarInexistente(t *testing.T) {
	svc := NewSagService(&fakeSagRepo{ejemplarExiste: false})
	categoria := "vaquilla"
	err := svc.GuardarSag(context.Background(), "no-existe", EjemplarSag{PABCO: true, Categoria: &categoria})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
	}
}

func TestGuardarSagEjemplarExistentePersiste(t *testing.T) {
	repo := &fakeSagRepo{ejemplarExiste: true}
	svc := NewSagService(repo)
	categoria := "vaquilla"
	sag := EjemplarSag{PABCO: true, Categoria: &categoria, ExisteEnSag: true}

	if err := svc.GuardarSag(context.Background(), "abc", sag); err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if repo.savedID != "abc" {
		t.Fatalf("esperaba persistir contra ejemplar_id=abc, got %q", repo.savedID)
	}
	if !repo.saved.PABCO || repo.saved.Categoria == nil || *repo.saved.Categoria != "vaquilla" || !repo.saved.ExisteEnSag {
		t.Fatalf("datos SAG persistidos inválidos: %+v", repo.saved)
	}
}

func TestObtenerSagEjemplarInexistente(t *testing.T) {
	svc := NewSagService(&fakeSagRepo{ejemplarExiste: false})
	if _, err := svc.ObtenerSag(context.Background(), "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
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

func TestEnsamblarFichaMarcaDiioVigente(t *testing.T) {
	baja := time.Now()
	diios := []Diio{
		{ID: 1, DiioCompleto: "A", FechaBaja: &baja},
		{ID: 2, DiioCompleto: "B", FechaBaja: nil},
	}
	sag := &EjemplarSag{PABCO: true}
	e := Ejemplar{ID: "e1", CodigoInterno: "V1"}

	f := EnsamblarFicha(e, sag, diios)

	if f.ID != "e1" || f.CodigoInterno != "V1" {
		t.Fatalf("ejemplar embebido inválido: %+v", f.Ejemplar)
	}
	if f.Sag != sag {
		t.Fatalf("esperaba conservar el puntero sag recibido")
	}
	if f.DiioVigente == nil || f.DiioVigente.ID != 2 {
		t.Fatalf("esperaba diio vigente id=2, got %+v", f.DiioVigente)
	}
	if len(f.Diios) != 2 {
		t.Fatalf("esperaba conservar los 2 diios del historial, got %d", len(f.Diios))
	}
}

func TestEnsamblarFichaSinDiioVigente(t *testing.T) {
	baja := time.Now()
	diios := []Diio{{ID: 1, FechaBaja: &baja}}

	f := EnsamblarFicha(Ejemplar{ID: "e1"}, nil, diios)

	if f.DiioVigente != nil {
		t.Fatalf("esperaba sin diio vigente, got %+v", f.DiioVigente)
	}
	if f.Sag != nil {
		t.Fatalf("esperaba sag nil, got %+v", f.Sag)
	}
}
