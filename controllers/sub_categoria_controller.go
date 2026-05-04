package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllSubCategoria(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_categoria, electronico, vehiculos, ropa, libros, muebles, juguetes, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."sub_Categoria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.SubCategoria
	for rows.Next() {
		var s models.SubCategoria
		rows.Scan(&s.ID_Categoria, &s.Electronico, &s.Vehiculos, &s.Ropa, &s.Libros, &s.Muebles, &s.Juguetes, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
		list = append(list, s)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetSubCategoriaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.SubCategoria
	err := config.DB.QueryRow(
		`SELECT id_categoria, electronico, vehiculos, ropa, libros, muebles, juguetes, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."sub_Categoria" WHERE id_categoria=$1`, id).
		Scan(&s.ID_Categoria, &s.Electronico, &s.Vehiculos, &s.Ropa, &s.Libros, &s.Muebles, &s.Juguetes, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Categoria no encontrada"})
		return
	}
	respondJSON(w, 200, s)
}

//create sub categoria
func CreateSubCategoria(w http.ResponseWriter, r *http.Request) {
	var s models.SubCategoria
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."sub_Categoria" (electronico, vehiculos, ropa, libros, muebles, juguetes, activo) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id_categoria`,
		s.Electronico, s.Vehiculos, s.Ropa, s.Libros, s.Muebles, s.Juguetes, s.Activo,
	).Scan(&s.ID_Categoria)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, s)
}

//update sub categoria
func UpdateSubCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.SubCategoria
	json.NewDecoder(r.Body).Decode(&s)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."sub_Categoria" SET electronico=$1, vehiculos=$2, ropa=$3, libros=$4, muebles=$5, juguetes=$6, activo=$7 WHERE id_categoria=$8`,
		s.Electronico, s.Vehiculos, s.Ropa, s.Libros, s.Muebles, s.Juguetes, s.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Categoria actualizada correctamente"})
}

//delete sub categoria
func DeleteSubCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."sub_Categoria" WHERE id_categoria=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Categoria eliminada correctamente"})
}
