package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//get all
func GetAllBienDigital(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_bien_digital, id_publicacion, tipo_archivo, tamano_mb, licencia, acceso_inmediato, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."BienDigital"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.BienDigital
	for rows.Next() {
		var b models.BienDigital
		rows.Scan(&b.ID_BienDigital, &b.ID_Publicacion, &b.TipoArchivo, &b.TamanoMB, &b.Licencia, &b.AccesoInmediato, &b.Activo, &b.FechaCreacion, &b.FechaModificacion)
		list = append(list, b)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetBienDigitalByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var b models.BienDigital
	err := config.DB.QueryRow(
		`SELECT id_bien_digital, id_publicacion, tipo_archivo, tamano_mb, licencia, acceso_inmediato, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."BienDigital" WHERE id_bien_digital=$1`, id).
		Scan(&b.ID_BienDigital, &b.ID_Publicacion, &b.TipoArchivo, &b.TamanoMB, &b.Licencia, &b.AccesoInmediato, &b.Activo, &b.FechaCreacion, &b.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Bien digital no encontrado"})
		return
	}
	respondJSON(w, 200, b)
}

//create bien digital
func CreateBienDigital(w http.ResponseWriter, r *http.Request) {
	var b models.BienDigital
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."BienDigital" (id_publicacion, tipo_archivo, tamano_mb, licencia, acceso_inmediato, activo) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id_bien_digital`,
		b.ID_Publicacion, b.TipoArchivo, b.TamanoMB, b.Licencia, b.AccesoInmediato, b.Activo,
	).Scan(&b.ID_BienDigital)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, b)
}

//update bien digital
func UpdateBienDigital(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var b models.BienDigital
	json.NewDecoder(r.Body).Decode(&b)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."BienDigital" SET tipo_archivo=$1, tamano_mb=$2, licencia=$3, acceso_inmediato=$4, activo=$5 WHERE id_bien_digital=$6`,
		b.TipoArchivo, b.TamanoMB, b.Licencia, b.AccesoInmediato, b.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Bien digital actualizado correctamente"})
}

//delete bien digital
func DeleteBienDigital(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."BienDigital" WHERE id_bien_digital=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Bien digital eliminado correctamente"})
}
