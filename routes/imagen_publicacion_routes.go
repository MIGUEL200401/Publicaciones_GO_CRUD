package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla ImagenPublicacion
func RegisterImagenPublicacionRoutes(r *mux.Router) {
	r.HandleFunc("/imagenes-publicacion", controllers.GetAllImagenPublicacion).Methods("GET")
	r.HandleFunc("/imagenes-publicacion/{id}", controllers.GetImagenPublicacionByID).Methods("GET")
	r.HandleFunc("/imagenes-publicacion", controllers.CreateImagenPublicacion).Methods("POST")
	r.HandleFunc("/imagenes-publicacion/{id}", controllers.UpdateImagenPublicacion).Methods("PUT")
	r.HandleFunc("/imagenes-publicacion/{id}", controllers.DeleteImagenPublicacion).Methods("DELETE")
}
