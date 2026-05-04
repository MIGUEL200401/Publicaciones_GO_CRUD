package models

import "time"

type ImagenPublicacion struct {
	ID_Imagen         int       `json:"id_imagen"`
	ID_Publicacion    int       `json:"id_publicacion"`
	URL               string    `json:"url"`
	Tipo              string    `json:"tipo"`
	Orden             int       `json:"orden"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
