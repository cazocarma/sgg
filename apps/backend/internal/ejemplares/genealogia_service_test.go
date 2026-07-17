package ejemplares

import (
	"context"
	"errors"
	"testing"
	"time"
)

// nodoFake es la fila mínima (madre_id/padre_id/codigo_interno) que expone
// fakePadresRepo para armar árboles de prueba sin tocar la base de datos.
type nodoFake struct {
	madreID *string
	padreID *string
	codigo  string
}

type fakePadresRepo struct {
	nodos map[string]nodoFake
}

func (f *fakePadresRepo) padres(_ context.Context, id string) (*string, *string, string, error) {
	n, ok := f.nodos[id]
	if !ok {
		return nil, nil, "", ErrNotFound
	}
	return n.madreID, n.padreID, n.codigo, nil
}

func strPtr(s string) *string { return &s }

func TestAscendenciaArmaArbolYRespetaCorteDeNiveles(t *testing.T) {
	// abuela -> madre -> cria, y una bisabuela más arriba de abuela para
	// verificar que niveles=2 corta justo después de abuela.
	repo := &fakePadresRepo{nodos: map[string]nodoFake{
		"cria":      {madreID: strPtr("madre"), codigo: "CRIA-1"},
		"madre":     {madreID: strPtr("abuela"), codigo: "MADRE-1"},
		"abuela":    {madreID: strPtr("bisabuela"), codigo: "ABUELA-1"},
		"bisabuela": {codigo: "BISABUELA-1"},
	}}
	svc := NewGenealogiaService(repo)

	nodo, err := svc.Ascendencia(context.Background(), "cria", 2)
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	if nodo.CodigoInterno != "CRIA-1" {
		t.Fatalf("raíz inválida: %+v", nodo)
	}
	if nodo.Madre == nil || nodo.Madre.CodigoInterno != "MADRE-1" {
		t.Fatalf("esperaba madre MADRE-1, got %+v", nodo.Madre)
	}
	if nodo.Madre.Madre == nil || nodo.Madre.Madre.CodigoInterno != "ABUELA-1" {
		t.Fatalf("esperaba abuela ABUELA-1, got %+v", nodo.Madre.Madre)
	}
	if nodo.Madre.Madre.Madre != nil {
		t.Fatalf("niveles=2 debía cortar antes de bisabuela, got %+v", nodo.Madre.Madre.Madre)
	}
	if nodo.Padre != nil {
		t.Fatalf("no debía haber padre en este árbol, got %+v", nodo.Padre)
	}
}

func TestAscendenciaNivelesPorDefectoYClamp(t *testing.T) {
	// cadena de 8 generaciones (n0..n7) para poder distinguir default=3 de clamp=6.
	nodos := map[string]nodoFake{}
	for i := 0; i <= 7; i++ {
		nodos[nombreNivel(i)] = nodoFake{codigo: nombreNivel(i)}
	}
	// enlazar madre_id de ni hacia n(i+1)
	for i := 0; i <= 6; i++ {
		madre := nombreNivel(i + 1)
		n := nodos[nombreNivel(i)]
		n.madreID = strPtr(madre)
		nodos[nombreNivel(i)] = n
	}
	repo := &fakePadresRepo{nodos: nodos}
	svc := NewGenealogiaService(repo)

	// default (niveles<=0 → 3): n0 -> n1 -> n2 -> n3, corte antes de n4.
	nodo, err := svc.Ascendencia(context.Background(), "n0", 0)
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	n3 := nodo.Madre.Madre.Madre
	if n3 == nil || n3.CodigoInterno != "n3" {
		t.Fatalf("default niveles=3 esperaba llegar a n3, got %+v", n3)
	}
	if n3.Madre != nil {
		t.Fatalf("default niveles=3 debía cortar en n3, got madre %+v", n3.Madre)
	}

	// clamp (niveles=999 → 6): n0..n6, corte antes de n7.
	nodo, err = svc.Ascendencia(context.Background(), "n0", 999)
	if err != nil {
		t.Fatalf("inesperado: %v", err)
	}
	n6 := nodo.Madre.Madre.Madre.Madre.Madre.Madre
	if n6 == nil || n6.CodigoInterno != "n6" {
		t.Fatalf("clamp niveles=6 esperaba llegar a n6, got %+v", n6)
	}
	if n6.Madre != nil {
		t.Fatalf("clamp niveles=6 debía cortar en N6, got madre %+v", n6.Madre)
	}
}

func nombreNivel(i int) string {
	return "n" + string(rune('0'+i))
}

func TestAscendenciaCortaCicloSinColgar(t *testing.T) {
	// ciclo a -> b -> a por madre_id; el corte por visitados debe evitar
	// recursión infinita.
	repo := &fakePadresRepo{nodos: map[string]nodoFake{
		"a": {madreID: strPtr("b"), codigo: "A"},
		"b": {madreID: strPtr("a"), codigo: "B"},
	}}
	svc := NewGenealogiaService(repo)

	type resultado struct {
		nodo *GenealogiaNodo
		err  error
	}
	ch := make(chan resultado, 1)
	go func() {
		nodo, err := svc.Ascendencia(context.Background(), "a", 6)
		ch <- resultado{nodo, err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("inesperado: %v", r.err)
		}
		if r.nodo.Madre == nil || r.nodo.Madre.CodigoInterno != "B" {
			t.Fatalf("esperaba madre B, got %+v", r.nodo.Madre)
		}
		if r.nodo.Madre.Madre != nil {
			t.Fatalf("esperaba corte de ciclo b->a, got %+v", r.nodo.Madre.Madre)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Ascendencia no terminó: posible ciclo infinito sin cortar por visitados")
	}
}

func TestAscendenciaPermiteAncestroCompartidoPorConsanguinidad(t *testing.T) {
	// linebreeding real: "toroX" es a la vez abuelo materno y abuelo paterno
	// de "cria" (madre y padre de cria comparten el mismo padre=toroX). El
	// set de visitados por rama NO debe podar la segunda aparición de toroX.
	repo := &fakePadresRepo{nodos: map[string]nodoFake{
		"cria":  {madreID: strPtr("madre"), padreID: strPtr("padre"), codigo: "CRIA"},
		"madre": {padreID: strPtr("toroX"), codigo: "MADRE"},
		"padre": {padreID: strPtr("toroX"), codigo: "PADRE"},
		"toroX": {codigo: "TOROX"},
	}}
	svc := NewGenealogiaService(repo)

	type resultado struct {
		nodo *GenealogiaNodo
		err  error
	}
	ch := make(chan resultado, 1)
	go func() {
		nodo, err := svc.Ascendencia(context.Background(), "cria", 6)
		ch <- resultado{nodo, err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("inesperado: %v", r.err)
		}
		if r.nodo.Madre == nil || r.nodo.Madre.Padre == nil || r.nodo.Madre.Padre.CodigoInterno != "TOROX" {
			t.Fatalf("esperaba toroX bajo la rama materna, got %+v", r.nodo.Madre)
		}
		if r.nodo.Padre == nil || r.nodo.Padre.Padre == nil || r.nodo.Padre.Padre.CodigoInterno != "TOROX" {
			t.Fatalf("esperaba toroX bajo la rama paterna (no debe podarse por consanguinidad), got %+v", r.nodo.Padre)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Ascendencia no terminó: posible ciclo infinito")
	}
}

func TestAscendenciaRaizInexistente(t *testing.T) {
	svc := NewGenealogiaService(&fakePadresRepo{nodos: map[string]nodoFake{}})
	if _, err := svc.Ascendencia(context.Background(), "no-existe", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, got %v", err)
	}
}
