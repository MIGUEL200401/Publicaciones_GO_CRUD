package models

import "time"

type Servicio struct {
	ID_Servicio       int       `json:"id_servicio"`
	ID_Publicacion    int       `json:"id_publicacion"`
	Duracion          string    `json:"duracion"`
	Modalidad         string    `json:"modalidad"`
	Disponibilidad    string    `json:"disponibilidad"`
	Requisitos        string    `json:"requisitos"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
