package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllEstadoPublicacion(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_estado, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."EstadoPublicacion"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.EstadoPublicacion
	for rows.Next() {
		var e models.EstadoPublicacion
		rows.Scan(&e.ID_Estado, &e.Activo, &e.FechaCreacion, &e.FechaModificacion)
		list = append(list, e)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetEstadoPublicacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var e models.EstadoPublicacion
	err := config.DB.QueryRow(
		`SELECT id_estado, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."EstadoPublicacion" WHERE id_estado=$1`, id).
		Scan(&e.ID_Estado, &e.Activo, &e.FechaCreacion, &e.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Estado no encontrado"})
		return
	}
	respondJSON(w, 200, e)
}

//create estado publicacion
func CreateEstadoPublicacion(w http.ResponseWriter, r *http.Request) {
	var e models.EstadoPublicacion
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."EstadoPublicacion" (activo) VALUES ($1) RETURNING id_estado`,
		e.Activo,
	).Scan(&e.ID_Estado)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, e)
}

//update estado publicacion
func UpdateEstadoPublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var e models.EstadoPublicacion
	json.NewDecoder(r.Body).Decode(&e)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."EstadoPublicacion" SET activo=$1 WHERE id_estado=$2`,
		e.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Estado actualizado correctamente"})
}

//delete estado publicacion
func DeleteEstadoPublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."EstadoPublicacion" WHERE id_estado=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Estado eliminado correctamente"})
}
