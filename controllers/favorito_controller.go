package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllFavorito(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_favorito, id_usuario, id_publicacion, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Favorito"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Favorito
	for rows.Next() {
		var f models.Favorito
		rows.Scan(&f.ID_Favorito, &f.ID_Usuario, &f.ID_Publicacion, &f.Activo, &f.FechaCreacion, &f.FechaModificacion)
		list = append(list, f)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetFavoritoByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var f models.Favorito
	err := config.DB.QueryRow(
		`SELECT id_favorito, id_usuario, id_publicacion, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Favorito" WHERE id_favorito=$1`, id).
		Scan(&f.ID_Favorito, &f.ID_Usuario, &f.ID_Publicacion, &f.Activo, &f.FechaCreacion, &f.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Favorito no encontrado"})
		return
	}
	respondJSON(w, 200, f)
}

//create favorito
func CreateFavorito(w http.ResponseWriter, r *http.Request) {
	var f models.Favorito
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."Favorito" (id_usuario, id_publicacion, activo) VALUES ($1,$2,$3) RETURNING id_favorito`,
		f.ID_Usuario, f.ID_Publicacion, f.Activo,
	).Scan(&f.ID_Favorito)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, f)
}

//update favorito
func UpdateFavorito(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var f models.Favorito
	json.NewDecoder(r.Body).Decode(&f)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."Favorito" SET id_usuario=$1, id_publicacion=$2, activo=$3 WHERE id_favorito=$4`,
		f.ID_Usuario, f.ID_Publicacion, f.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Favorito actualizado correctamente"})
}

//delete favorito
func DeleteFavorito(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."Favorito" WHERE id_favorito=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Favorito eliminado correctamente"})
}
