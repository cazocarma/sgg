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

// Filtro describe los criterios opcionales de búsqueda para Listar.
type Filtro struct {
	EspecieID          *int16
	DuenoID            *int32
	Estado             *string
	EstadoReproductivo *string
	EstablecimientoID  *int32
	ConDiio            *bool
	Buscar             string
}
