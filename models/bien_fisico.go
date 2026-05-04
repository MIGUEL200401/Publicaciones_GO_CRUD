package models

import "time"

type BienFisico struct {
	ID_Bien           int       `json:"id_bien"`
	ID_Publicacion    int       `json:"id_publicacion"`
	EstadoProducto    string    `json:"estado_producto"`
	Marca             string    `json:"marca"`
	Modelo            string    `json:"modelo"`
	Color             string    `json:"color"`
	Peso              float64   `json:"peso"`
	Dimensiones       string    `json:"dimensiones"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}
