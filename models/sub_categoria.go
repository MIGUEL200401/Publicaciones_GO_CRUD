package models

import "time"

type SubCategoria struct {
	ID_Categoria      int       `json:"id_categoria"`
	Electronico       string    `json:"electronico"`
	Vehiculos         string    `json:"vehiculos"`
	Ropa              string    `json:"ropa"`
	Libros            string    `json:"libros"`
	Muebles           string    `json:"muebles"`
	Juguetes          string    `json:"juguetes"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
