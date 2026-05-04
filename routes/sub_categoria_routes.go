package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla sub_Categoria
func RegisterSubCategoriaRoutes(r *mux.Router) {
	r.HandleFunc("/sub-categorias", controllers.GetAllSubCategoria).Methods("GET")
	r.HandleFunc("/sub-categorias/{id}", controllers.GetSubCategoriaByID).Methods("GET")
	r.HandleFunc("/sub-categorias", controllers.CreateSubCategoria).Methods("POST")
	r.HandleFunc("/sub-categorias/{id}", controllers.UpdateSubCategoria).Methods("PUT")
	r.HandleFunc("/sub-categorias/{id}", controllers.DeleteSubCategoria).Methods("DELETE")
}
