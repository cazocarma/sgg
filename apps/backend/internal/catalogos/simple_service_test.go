package catalogos

import (
	"context"
	"testing"
)

type fakeDuenoRepo struct {
	items  map[int32]Dueno
	nextID int32
}

func newFakeDuenoRepo() *fakeDuenoRepo { return &fakeDuenoRepo{items: map[int32]Dueno{}, nextID: 1} }
func (f *fakeDuenoRepo) ListDueno(context.Context) ([]Dueno, error) {
	var o []Dueno
	for _, d := range f.items {
		o = append(o, d)
	}
	return o, nil
}
func (f *fakeDuenoRepo) GetDueno(_ context.Context, id int32) (Dueno, error) {
	d, ok := f.items[id]
	if !ok {
		return Dueno{}, ErrNotFound
	}
	return d, nil
}
func (f *fakeDuenoRepo) CreateDueno(_ context.Context, d Dueno) (Dueno, error) {
	d.ID = f.nextID
	f.nextID++
	f.items[d.ID] = d
	return d, nil
}
func (f *fakeDuenoRepo) UpdateDueno(_ context.Context, d Dueno) (Dueno, error) {
	if _, ok := f.items[d.ID]; !ok {
		return Dueno{}, ErrNotFound
	}
	f.items[d.ID] = d
	return d, nil
}

func TestDuenoCreateValida(t *testing.T) {
	svc := NewDuenoService(newFakeDuenoRepo())
	if _, err := svc.Create(context.Background(), Dueno{Nombre: " "}); err == nil {
		t.Fatal("esperaba error por nombre vacío")
	}
	d, err := svc.Create(context.Background(), Dueno{Nombre: "Arturo"})
	if err != nil || d.ID == 0 || !d.Activo {
		t.Fatalf("creado inválido: %+v err=%v", d, err)
	}
}

func TestProductoTipoValido(t *testing.T) {
	if err := validarProducto(ProductoSanitario{Nombre: "X", Tipo: "cualquiera"}); err == nil {
		t.Fatal("esperaba error por tipo inválido")
	}
	if err := validarProducto(ProductoSanitario{Nombre: "COVEXIN 10", Tipo: "vacuna"}); err != nil {
		t.Fatalf("tipo válido rechazado: %v", err)
	}
}
