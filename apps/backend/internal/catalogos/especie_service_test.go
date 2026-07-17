package catalogos

import (
	"context"
	"errors"
	"testing"
)

type fakeEspecieRepo struct {
	items  map[int16]Especie
	nextID int16
	create func(Especie) (Especie, error)
}

func newFakeEspecieRepo() *fakeEspecieRepo {
	return &fakeEspecieRepo{items: map[int16]Especie{}, nextID: 1}
}
func (f *fakeEspecieRepo) List(context.Context) ([]Especie, error) {
	var out []Especie
	for _, e := range f.items {
		out = append(out, e)
	}
	return out, nil
}
func (f *fakeEspecieRepo) Get(_ context.Context, id int16) (Especie, error) {
	e, ok := f.items[id]
	if !ok {
		return Especie{}, ErrNotFound
	}
	return e, nil
}
func (f *fakeEspecieRepo) Create(_ context.Context, e Especie) (Especie, error) {
	if f.create != nil {
		return f.create(e)
	}
	e.ID = f.nextID
	f.nextID++
	f.items[e.ID] = e
	return e, nil
}
func (f *fakeEspecieRepo) Update(_ context.Context, e Especie) (Especie, error) {
	if _, ok := f.items[e.ID]; !ok {
		return Especie{}, ErrNotFound
	}
	f.items[e.ID] = e
	return e, nil
}

func TestEspecieCreateValida(t *testing.T) {
	svc := NewEspecieService(newFakeEspecieRepo())
	if _, err := svc.Create(context.Background(), Especie{Codigo: "", Nombre: "Bovino"}); err == nil {
		t.Fatal("esperaba error de validación por codigo vacío")
	}
	e, err := svc.Create(context.Background(), Especie{Codigo: "bovino", Nombre: "Bovino", UsaGenetica: true})
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if e.ID == 0 || !e.UsaGenetica {
		t.Fatalf("creado inválido: %+v", e)
	}
}

func TestEspecieCreateConflicto(t *testing.T) {
	repo := newFakeEspecieRepo()
	repo.create = func(Especie) (Especie, error) { return Especie{}, ErrConflict }
	svc := NewEspecieService(repo)
	_, err := svc.Create(context.Background(), Especie{Codigo: "bovino", Nombre: "Bovino"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("esperaba ErrConflict, got %v", err)
	}
}
