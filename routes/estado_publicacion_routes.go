package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla EstadoPublicacion
func RegisterEstadoPublicacionRoutes(r *mux.Router) {
	r.HandleFunc("/estados-publicacion", controllers.GetAllEstadoPublicacion).Methods("GET")
	r.HandleFunc("/estados-publicacion/{id}", controllers.GetEstadoPublicacionByID).Methods("GET")
	r.HandleFunc("/estados-publicacion", controllers.CreateEstadoPublicacion).Methods("POST")
	r.HandleFunc("/estados-publicacion/{id}", controllers.UpdateEstadoPublicacion).Methods("PUT")
	r.HandleFunc("/estados-publicacion/{id}", controllers.DeleteEstadoPublicacion).Methods("DELETE")
}
