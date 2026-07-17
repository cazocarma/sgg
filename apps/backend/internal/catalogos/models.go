package catalogos

type Especie struct {
	ID          int16  `json:"id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	UsaGenetica bool   `json:"usa_genetica"`
	UsaIA       bool   `json:"usa_ia"`
	UsaDiio     bool   `json:"usa_diio"`
	Activo      bool   `json:"activo"`
}

type Raza struct {
	ID        int32  `json:"id"`
	EspecieID int16  `json:"especie_id"`
	Nombre    string `json:"nombre"`
	Activo    bool   `json:"activo"`
}

type TipoAnimal struct {
	ID        int32  `json:"id"`
	EspecieID int16  `json:"especie_id"`
	Nombre    string `json:"nombre"`
	Activo    bool   `json:"activo"`
}

type Dueno struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
}

type Establecimiento struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	RolSag string `json:"rol_sag"`
	Activo bool   `json:"activo"`
}

type ProductoSanitario struct {
	ID     int32  `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
	Activo bool   `json:"activo"`
}
