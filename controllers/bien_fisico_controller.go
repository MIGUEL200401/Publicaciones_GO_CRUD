package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllBienFisico(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_bien, id_publicacion, estado_producto, marca, modelo, color, peso, dimensiones, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."BienFisico"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.BienFisico
	for rows.Next() {
		var b models.BienFisico
		rows.Scan(&b.ID_Bien, &b.ID_Publicacion, &b.EstadoProducto, &b.Marca, &b.Modelo, &b.Color, &b.Peso, &b.Dimensiones, &b.Activo, &b.FechaCreacion, &b.FechaModificacion)
		list = append(list, b)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetBienFisicoByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var b models.BienFisico
	err := config.DB.QueryRow(
		`SELECT id_bien, id_publicacion, estado_producto, marca, modelo, color, peso, dimensiones, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."BienFisico" WHERE id_bien=$1`, id).
		Scan(&b.ID_Bien, &b.ID_Publicacion, &b.EstadoProducto, &b.Marca, &b.Modelo, &b.Color, &b.Peso, &b.Dimensiones, &b.Activo, &b.FechaCreacion, &b.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Bien fisico no encontrado"})
		return
	}
	respondJSON(w, 200, b)
}

//create bien fisico
func CreateBienFisico(w http.ResponseWriter, r *http.Request) {
	var b models.BienFisico
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."BienFisico" (id_publicacion, estado_producto, marca, modelo, color, peso, dimensiones, activo) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id_bien`,
		b.ID_Publicacion, b.EstadoProducto, b.Marca, b.Modelo, b.Color, b.Peso, b.Dimensiones, b.Activo,
	).Scan(&b.ID_Bien)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, b)
}

//update bien fisico
func UpdateBienFisico(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var b models.BienFisico
	json.NewDecoder(r.Body).Decode(&b)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."BienFisico" SET estado_producto=$1, marca=$2, modelo=$3, color=$4, peso=$5, dimensiones=$6, activo=$7 WHERE id_bien=$8`,
		b.EstadoProducto, b.Marca, b.Modelo, b.Color, b.Peso, b.Dimensiones, b.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Bien fisico actualizado correctamente"})
}

//delete bien fisico
func DeleteBienFisico(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."BienFisico" WHERE id_bien=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Bien fisico eliminado correctamente"})
}
