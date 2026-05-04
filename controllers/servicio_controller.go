package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllServicio(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_servicio, id_publicacion, duracion, modalidad, disponibilidad, requisitos, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Servicio"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Servicio
	for rows.Next() {
		var s models.Servicio
		rows.Scan(&s.ID_Servicio, &s.ID_Publicacion, &s.Duracion, &s.Modalidad, &s.Disponibilidad, &s.Requisitos, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
		list = append(list, s)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetServicioByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.Servicio
	err := config.DB.QueryRow(
		`SELECT id_servicio, id_publicacion, duracion, modalidad, disponibilidad, requisitos, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Servicio" WHERE id_servicio=$1`, id).
		Scan(&s.ID_Servicio, &s.ID_Publicacion, &s.Duracion, &s.Modalidad, &s.Disponibilidad, &s.Requisitos, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Servicio no encontrado"})
		return
	}
	respondJSON(w, 200, s)
}

//create servicio
func CreateServicio(w http.ResponseWriter, r *http.Request) {
	var s models.Servicio
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."Servicio" (id_publicacion, duracion, modalidad, disponibilidad, requisitos, activo) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id_servicio`,
		s.ID_Publicacion, s.Duracion, s.Modalidad, s.Disponibilidad, s.Requisitos, s.Activo,
	).Scan(&s.ID_Servicio)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, s)
}

//update servicio
func UpdateServicio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.Servicio
	json.NewDecoder(r.Body).Decode(&s)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."Servicio" SET duracion=$1, modalidad=$2, disponibilidad=$3, requisitos=$4, activo=$5 WHERE id_servicio=$6`,
		s.Duracion, s.Modalidad, s.Disponibilidad, s.Requisitos, s.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio actualizado correctamente"})
}

//delete servicio
func DeleteServicio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."Servicio" WHERE id_servicio=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio eliminado correctamente"})
}
