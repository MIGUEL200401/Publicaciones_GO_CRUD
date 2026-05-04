package models

import "time"

type EstadoPublicacion struct {
	ID_Estado         int       `json:"id_estado"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
