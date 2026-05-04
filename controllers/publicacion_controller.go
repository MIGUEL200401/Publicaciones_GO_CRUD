package controllers

import (
	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" //libreria crear rutas
)

//getAll publicaciones con filtros opcionales
func GetAllPublicacion(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_publicacion, id_usuario, id_estado, titulo, descripcion, tipo, visibilidad, departamento, municipio, barrio, disponible_para_trueque, cantidad_disponible, prioridad, mensaje_contacto, vistas, favoritos, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Publicacion" WHERE 1=1`

	// query params dinamicos
	tipo := r.URL.Query().Get("tipo")
	municipio := r.URL.Query().Get("municipio")

	if tipo != "" {
		query += " AND tipo = '" + tipo + "'"
	}
	if municipio != "" {
		query += " AND municipio LIKE '%" + municipio + "%'"
	}

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Publicacion
	for rows.Next() {
		var p models.Publicacion
		rows.Scan(&p.ID_Publicacion, &p.ID_Usuario, &p.ID_Estado, &p.Titulo, &p.Descripcion, &p.Tipo, &p.Visibilidad, &p.Departamento, &p.Municipio, &p.Barrio, &p.DisponibleParaTrueque, &p.CantidadDisponible, &p.Prioridad, &p.MensajeContacto, &p.Vistas, &p.Favoritos, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
		list = append(list, p)
	}
	respondJSON(w, 200, list)
}

//get by id
func GetPublicacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Publicacion
	err := config.DB.QueryRow(
		`SELECT id_publicacion, id_usuario, id_estado, titulo, descripcion, tipo, visibilidad, departamento, municipio, barrio, disponible_para_trueque, cantidad_disponible, prioridad, mensaje_contacto, vistas, favoritos, activo, fecha_creacion, fecha_modificacion FROM "Publicaciones"."Publicacion" WHERE id_publicacion=$1`, id).
		Scan(&p.ID_Publicacion, &p.ID_Usuario, &p.ID_Estado, &p.Titulo, &p.Descripcion, &p.Tipo, &p.Visibilidad, &p.Departamento, &p.Municipio, &p.Barrio, &p.DisponibleParaTrueque, &p.CantidadDisponible, &p.Prioridad, &p.MensajeContacto, &p.Vistas, &p.Favoritos, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Publicacion no encontrada"})
		return
	}
	respondJSON(w, 200, p)
}

//create publicacion
func CreatePublicacion(w http.ResponseWriter, r *http.Request) {
	var p models.Publicacion
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	err := config.DB.QueryRow(
		`INSERT INTO "Publicaciones"."Publicacion" (id_usuario, id_estado, titulo, descripcion, tipo, visibilidad, departamento, municipio, barrio, disponible_para_trueque, cantidad_disponible, prioridad, mensaje_contacto, activo) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING id_publicacion`,
		p.ID_Usuario, p.ID_Estado, p.Titulo, p.Descripcion, p.Tipo, p.Visibilidad, p.Departamento, p.Municipio, p.Barrio, p.DisponibleParaTrueque, p.CantidadDisponible, p.Prioridad, p.MensajeContacto, p.Activo,
	).Scan(&p.ID_Publicacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, p)
}

//update publicacion
func UpdatePublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Publicacion
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(
		`UPDATE "Publicaciones"."Publicacion" SET titulo=$1, descripcion=$2, tipo=$3, visibilidad=$4, departamento=$5, municipio=$6, barrio=$7, disponible_para_trueque=$8, cantidad_disponible=$9, prioridad=$10, mensaje_contacto=$11, activo=$12 WHERE id_publicacion=$13`,
		p.Titulo, p.Descripcion, p.Tipo, p.Visibilidad, p.Departamento, p.Municipio, p.Barrio, p.DisponibleParaTrueque, p.CantidadDisponible, p.Prioridad, p.MensajeContacto, p.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Publicacion actualizada correctamente"})
}

//delete publicacion
func DeletePublicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Publicaciones"."Publicacion" WHERE id_publicacion=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Publicacion eliminada correctamente"})
}
