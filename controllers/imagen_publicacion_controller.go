package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllImagenPublicacion(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_imagen, id_publicacion, url, tipo, orden, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."ImagenPublicacion"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.ImagenPublicacion
	for rows.Next() {
		var i models.ImagenPublicacion
		rows.Scan(&i.ID_Imagen, &i.ID_Publicacion, &i.URL, &i.Tipo, &i.Orden, &i.Activo, &i.FechaCreacion, &i.FechaModificacion)
		list = append(list, i)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetImagenPublicacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var i models.ImagenPublicacion
	err := config.DB.QueryRow(
		`SELECT id_imagen, id_publicacion, url, tipo, orden, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."ImagenPublicacion" WHERE id_imagen=$1`, id).
		Scan(&i.ID_Imagen, &i.ID_Publicacion, &i.URL, &i.Tipo, &i.Orden, &i.Activo, &i.FechaCreacion, &i.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Imagen no encontrada"})
		return
	}
	respondJSON(w, 200, i)
}

//create imagen publicacion
func CreateImagenPublicacion(w http.ResponseWriter, r *http.Request) {
	var i models.ImagenPublicacion
	if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."ImagenPublicacion" (id_publicacion, url, tipo, orden, activo) VALUES ($1,$2,$3,$4,$5) RETURNING id_imagen`,
		i.ID_Publicacion, i.URL, i.Tipo, i.Orden, i.Activo,
	).Scan(&i.ID_Imagen)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, i)
}

//update imagen publicacion
func UpdateImagenPublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var i models.ImagenPublicacion
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."ImagenPublicacion" SET url=$1, tipo=$2, orden=$3, activo=$4 WHERE id_imagen=$5`,
		i.URL, i.Tipo, i.Orden, i.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Imagen actualizada correctamente"})
}

//delete imagen publicacion
func DeleteImagenPublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."ImagenPublicacion" WHERE id_imagen=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Imagen eliminada correctamente"})
}
