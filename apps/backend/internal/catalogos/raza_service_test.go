package catalogos

import (
	"context"
	"testing"
)

type fakeRazaRepo struct {
	items  map[int32]Raza
	nextID int32
}

func newFakeRazaRepo() *fakeRazaRepo { return &fakeRazaRepo{items: map[int32]Raza{}, nextID: 1} }
func (f *fakeRazaRepo) ListRaza(_ context.Context, especieID int16) ([]Raza, error) {
	var out []Raza
	for _, r := range f.items {
		if r.EspecieID == especieID {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeRazaRepo) GetRaza(_ context.Context, id int32) (Raza, error) {
	r, ok := f.items[id]
	if !ok {
		return Raza{}, ErrNotFound
	}
	return r, nil
}
func (f *fakeRazaRepo) CreateRaza(_ context.Context, r Raza) (Raza, error) {
	r.ID = f.nextID
	f.nextID++
	f.items[r.ID] = r
	return r, nil
}
func (f *fakeRazaRepo) UpdateRaza(_ context.Context, r Raza) (Raza, error) {
	if _, ok := f.items[r.ID]; !ok {
		return Raza{}, ErrNotFound
	}
	f.items[r.ID] = r
	return r, nil
}

func TestRazaCreateValida(t *testing.T) {
	svc := NewRazaService(newFakeRazaRepo())
	if _, err := svc.Create(context.Background(), Raza{EspecieID: 0, Nombre: "Angus"}); err == nil {
		t.Fatal("esperaba error por especie_id inválido")
	}
	if _, err := svc.Create(context.Background(), Raza{EspecieID: 1, Nombre: " "}); err == nil {
		t.Fatal("esperaba error por nombre vacío")
	}
	r, err := svc.Create(context.Background(), Raza{EspecieID: 1, Nombre: "Angus Rojo"})
	if err != nil || r.ID == 0 || !r.Activo {
		t.Fatalf("creado inválido: %+v err=%v", r, err)
	}
}
