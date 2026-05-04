package models

import "time"

type Favorito struct {
	ID_Favorito       int       `json:"id_favorito"`
	ID_Usuario        int       `json:"id_usuario"`
	ID_Publicacion    int       `json:"id_publicacion"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
