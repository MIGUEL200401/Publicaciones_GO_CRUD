package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Publicacion
func RegisterPublicacionRoutes(r *mux.Router) {
	r.HandleFunc("/publicaciones", controllers.GetAllPublicacion).Methods("GET")
	r.HandleFunc("/publicaciones/{id}", controllers.GetPublicacionByID).Methods("GET")
	r.HandleFunc("/publicaciones", controllers.CreatePublicacion).Methods("POST")
	r.HandleFunc("/publicaciones/{id}", controllers.UpdatePublicacion).Methods("PUT")
	r.HandleFunc("/publicaciones/{id}", controllers.DeletePublicacion).Methods("DELETE")
}
