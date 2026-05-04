package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla PublicacionCategoria
func RegisterPublicacionCategoriaRoutes(r *mux.Router) {
	r.HandleFunc("/publicacion-categorias", controllers.GetAllPublicacionCategoria).Methods("GET")
	r.HandleFunc("/publicacion-categorias/{id}", controllers.GetPublicacionCategoriaByID).Methods("GET")
	r.HandleFunc("/publicacion-categorias", controllers.CreatePublicacionCategoria).Methods("POST")
	r.HandleFunc("/publicacion-categorias/{id}", controllers.UpdatePublicacionCategoria).Methods("PUT")
	r.HandleFunc("/publicacion-categorias/{id}", controllers.DeletePublicacionCategoria).Methods("DELETE")
}
