package models

import "time"

type Publicacion struct {
	ID_Publicacion          int       `json:"id_publicacion"`
	ID_Usuario              int       `json:"id_usuario"`
	ID_Estado               int       `json:"id_estado"`
	Titulo                  string    `json:"titulo"`
	Descripcion             string    `json:"descripcion"`
	Tipo                    string    `json:"tipo"`
	Visibilidad             string    `json:"visibilidad"`
	Departamento            string    `json:"departamento"`
	Municipio               string    `json:"municipio"`
	Barrio                  string    `json:"barrio"`
	DisponibleParaTrueque   bool      `json:"disponible_para_trueque"`
	CantidadDisponible      int       `json:"cantidad_disponible"`
	Prioridad               int       `json:"prioridad"`
	MensajeContacto         string    `json:"mensaje_contacto"`
	Vistas                  int       `json:"vistas"`
	Favoritos               int       `json:"favoritos"`
	Activo                  bool      `json:"activo"`
	FechaCreacion           time.Time `json:"fecha_creacion"`
	FechaModificacion       time.Time `json:"fecha_modificacion"`
}
