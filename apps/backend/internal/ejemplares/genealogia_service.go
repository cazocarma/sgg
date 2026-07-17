package ejemplares

import (
	"context"
	"maps"
)

const (
	genealogiaNivelesDefault = 3
	genealogiaNivelesMax     = 6
)

// padresRepo abstrae la lectura de madre_id/padre_id + codigo_interno de un
// ejemplar. Es la dependencia mínima que necesita GenealogiaService (ISP) y
// permite un fake liviano en los tests del service.
type padresRepo interface {
	padres(ctx context.Context, id string) (madreID, padreID *string, codigo string, err error)
}

// GenealogiaService implementa el armado del árbol ascendente de genealogía
// de un ejemplar (madre_id/padre_id, recursivo hasta un número de niveles).
type GenealogiaService struct{ repo padresRepo }

func NewGenealogiaService(r padresRepo) *GenealogiaService { return &GenealogiaService{repo: r} }

// Ascendencia arma el árbol ascendente de genealogía de un ejemplar, subiendo
// por madre_id/padre_id hasta `niveles` generaciones por encima de la raíz
// (niveles<=0 usa el default 3; niveles>6 se recorta a 6). Corta ciclos con
// un set de IDs visitados POR RAMA: cada descenso a madre/padre recibe su
// propia copia del set (los ancestros del camino raíz-nodo actual, nada
// más), así un dato inconsistente dentro de un mismo camino (p. ej. a-b-a)
// nunca cuelga la recursión, pero un ancestro compartido por consanguinidad
// (el mismo reproductor como abuelo materno Y paterno) no se poda en la
// segunda rama. Retorna ErrNotFound si el id raíz no existe.
func (s *GenealogiaService) Ascendencia(ctx context.Context, id string, niveles int) (*GenealogiaNodo, error) {
	if niveles <= 0 {
		niveles = genealogiaNivelesDefault
	}
	if niveles > genealogiaNivelesMax {
		niveles = genealogiaNivelesMax
	}
	visitados := map[string]bool{}
	return s.construir(ctx, id, niveles, visitados)
}

// construir arma el nodo de `id` y, mientras queden niveles por subir y el
// ancestro correspondiente no esté ya visitado EN ESTE CAMINO, recurre en
// madre y padre. `visitados` es el set de ancestros del camino raíz-nodo
// actual únicamente: cada rama recibe su propia copia (maps.Clone) antes de
// marcar el nodo actual, de modo que un ancestro visitado en la rama materna
// no bloquea su aparición legítima en la rama paterna (o viceversa).
// nivelesRestantes cuenta generaciones de ANCESTROS por encima de este nodo
// (no incluye al nodo mismo).
func (s *GenealogiaService) construir(ctx context.Context, id string, nivelesRestantes int, visitados map[string]bool) (*GenealogiaNodo, error) {
	madreID, padreID, codigo, err := s.repo.padres(ctx, id)
	if err != nil {
		return nil, err
	}

	nodo := &GenealogiaNodo{ID: id, CodigoInterno: codigo}
	visitados[id] = true

	if nivelesRestantes <= 0 {
		return nodo, nil
	}

	if madreID != nil && !visitados[*madreID] {
		ramaMadre := maps.Clone(visitados)
		madre, err := s.construir(ctx, *madreID, nivelesRestantes-1, ramaMadre)
		if err != nil {
			return nil, err
		}
		nodo.Madre = madre
	}
	if padreID != nil && !visitados[*padreID] {
		ramaPadre := maps.Clone(visitados)
		padre, err := s.construir(ctx, *padreID, nivelesRestantes-1, ramaPadre)
		if err != nil {
			return nil, err
		}
		nodo.Padre = padre
	}

	return nodo, nil
}
