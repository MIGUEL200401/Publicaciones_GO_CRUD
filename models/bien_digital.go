package models

import "time"

type BienDigital struct {
	ID_BienDigital    int       `json:"id_bien_digital"`
	ID_Publicacion    int       `json:"id_publicacion"`
	TipoArchivo       string    `json:"tipo_archivo"`
	TamanoMB          float64   `json:"tamano_mb"`
	Licencia          string    `json:"licencia"`
	AccesoInmediato   bool      `json:"acceso_inmediato"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
