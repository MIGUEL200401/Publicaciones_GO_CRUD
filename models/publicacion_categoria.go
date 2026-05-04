package models

import "time"

type PublicacionCategoria struct {
	ID                int       `json:"id"`
	ID_Publicacion    int       `json:"id_publicacion"`
	ID_Categoria      int       `json:"id_categoria"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
