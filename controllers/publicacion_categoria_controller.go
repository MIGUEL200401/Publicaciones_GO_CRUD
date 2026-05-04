package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllPublicacionCategoria(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id, id_publicacion, id_categoria, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."PublicacionCategoria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.PublicacionCategoria
	for rows.Next() {
		var pc models.PublicacionCategoria
		rows.Scan(&pc.ID, &pc.ID_Publicacion, &pc.ID_Categoria, &pc.Activo, &pc.FechaCreacion, &pc.FechaModificacion)
		list = append(list, pc)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetPublicacionCategoriaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var pc models.PublicacionCategoria
	err := config.DB.QueryRow(
		`SELECT id, id_publicacion, id_categoria, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."PublicacionCategoria" WHERE id=$1`, id).
		Scan(&pc.ID, &pc.ID_Publicacion, &pc.ID_Categoria, &pc.Activo, &pc.FechaCreacion, &pc.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Registro no encontrado"})
		return
	}
	respondJSON(w, 200, pc)
}

//create publicacion categoria
func CreatePublicacionCategoria(w http.ResponseWriter, r *http.Request) {
	var pc models.PublicacionCategoria
	if err := json.NewDecoder(r.Body).Decode(&pc); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."PublicacionCategoria" (id_publicacion, id_categoria, activo) VALUES ($1,$2,$3) RETURNING id`,
		pc.ID_Publicacion, pc.ID_Categoria, pc.Activo,
	).Scan(&pc.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, pc)
}

//update publicacion categoria
func UpdatePublicacionCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var pc models.PublicacionCategoria
	json.NewDecoder(r.Body).Decode(&pc)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."PublicacionCategoria" SET id_publicacion=$1, id_categoria=$2, activo=$3 WHERE id=$4`,
		pc.ID_Publicacion, pc.ID_Categoria, pc.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "PublicacionCategoria actualizada correctamente"})
}

//delete publicacion categoria
func DeletePublicacionCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."PublicacionCategoria" WHERE id=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "PublicacionCategoria eliminada correctamente"})
}
