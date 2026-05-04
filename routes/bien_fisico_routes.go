package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla BienFisico
func RegisterBienFisicoRoutes(r *mux.Router) {
	r.HandleFunc("/bienes-fisicos", controllers.GetAllBienFisico).Methods("GET")
	r.HandleFunc("/bienes-fisicos/{id}", controllers.GetBienFisicoByID).Methods("GET")
	r.HandleFunc("/bienes-fisicos", controllers.CreateBienFisico).Methods("POST")
	r.HandleFunc("/bienes-fisicos/{id}", controllers.UpdateBienFisico).Methods("PUT")
	r.HandleFunc("/bienes-fisicos/{id}", controllers.DeleteBienFisico).Methods("DELETE")
}
