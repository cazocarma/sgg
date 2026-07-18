package ejemplares

import "time"

// Ejemplar representa un animal individual (sgg.ejemplar).
type Ejemplar struct {
	ID                 string     `json:"id"`
	CodigoInterno      string     `json:"codigo_interno"`
	EspecieID          int16      `json:"especie_id"`
	RazaID             *int32     `json:"raza_id"`
	TipoID             *int32     `json:"tipo_id"`
	Sexo               string     `json:"sexo"`
	FechaNacimiento    *time.Time `json:"fecha_nacimiento"`
	Estado             string     `json:"estado"`
	EstadoReproductivo *string    `json:"estado_reproductivo"`
	DuenoID            *int32     `json:"dueno_id"`
	EstablecimientoID  *int32     `json:"establecimiento_id"`
	MadreID            *string    `json:"madre_id"`
	PadreID            *string    `json:"padre_id"`
	Observaciones      *string    `json:"observaciones"`
	CreadoEn           time.Time  `json:"creado_en"`
	ActualizadoEn      time.Time  `json:"actualizado_en"`
}

// EjemplarSag representa el bloque 1:1 de seguimiento SAG de un ejemplar
// (sgg.ejemplar_sag).
type EjemplarSag struct {
	PABCO                       bool    `json:"pabco"`
	Categoria                   *string `json:"categoria"`
	EstablecimientoNacimientoID *int32  `json:"establecimiento_nacimiento_id"`
	HistorialAnabolicos         *string `json:"historial_anabolicos"`
	ExisteEnSag                 bool    `json:"existe_en_sag"`
	Notas                       *string `json:"notas"`
}

// Diio representa una fila de historial de arete/DIIO de un ejemplar
// (sgg.ejemplar_diio). A lo sumo una fila por ejemplar está vigente
// (FechaBaja == nil) en un momento dado.
type Diio struct {
	ID              int64      `json:"id"`
	DiioCompleto    string     `json:"diio_completo"`
	DiioSag         *string    `json:"diio_sag"`
	DiioFormateado  *string    `json:"diio_formateado"`
	FechaAsignacion time.Time  `json:"fecha_asignacion"`
	FechaBaja       *time.Time `json:"fecha_baja"`
	Motivo          string     `json:"motivo"`
	Observaciones   *string    `json:"observaciones"`
}

// GenealogiaNodo representa un nodo del árbol ascendente de genealogía de un
// ejemplar. Madre y Padre quedan nil (omitidos del JSON) cuando no hay más
// ancestros conocidos o se llegó al corte de niveles/ciclo.
type GenealogiaNodo struct {
	ID            string          `json:"id"`
	CodigoInterno string          `json:"codigo_interno"`
	Madre         *GenealogiaNodo `json:"madre,omitempty"`
	Padre         *GenealogiaNodo `json:"padre,omitempty"`
}

// Ficha es la vista completa de un ejemplar para GET /ejemplares/:id: sus
// datos base más el bloque SAG y el historial de DIIO, marcando cuál DIIO
// está vigente (FechaBaja == nil), si hay alguno.
type Ficha struct {
	Ejemplar
	Sag         *EjemplarSag `json:"sag"`
	DiioVigente *Diio        `json:"diio_vigente"`
	Diios       []Diio       `json:"diios"`
}

// Filtro describe los criterios opcionales de búsqueda para Listar.
type Filtro struct {
	EspecieID          *int16
	RazaID             *int32
	DuenoID            *int32
	Estado             *string
	EstadoReproductivo *string
	EstablecimientoID  *int32
	ConDiio            *bool
	Buscar             string
}
