package ejemplares

import "testing"

func TestBuildWhereRazaID(t *testing.T) {
	razaID := int32(7)
	where, args := buildWhere(Filtro{RazaID: &razaID})

	if where != "WHERE e.raza_id = $1" {
		t.Fatalf("where inesperado: %q", where)
	}
	if len(args) != 1 || args[0] != int32(7) {
		t.Fatalf("args inesperados: %#v", args)
	}
}

func TestBuildWhereVacio(t *testing.T) {
	where, args := buildWhere(Filtro{})
	if where != "" {
		t.Fatalf("where debería ser vacío, fue %q", where)
	}
	if len(args) != 0 {
		t.Fatalf("args deberían estar vacíos, fueron %#v", args)
	}
}

func TestBuildWhereCombinado(t *testing.T) {
	especieID := int16(1)
	razaID := int32(2)
	where, args := buildWhere(Filtro{EspecieID: &especieID, RazaID: &razaID})

	if where != "WHERE e.especie_id = $1 AND e.raza_id = $2" {
		t.Fatalf("where inesperado: %q", where)
	}
	if len(args) != 2 {
		t.Fatalf("se esperaban 2 args, fueron %#v", args)
	}
}
