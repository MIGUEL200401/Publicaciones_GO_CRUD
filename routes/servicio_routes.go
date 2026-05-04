package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Servicio
func RegisterServicioRoutes(r *mux.Router) {
	r.HandleFunc("/servicios", controllers.GetAllServicio).Methods("GET")
	r.HandleFunc("/servicios/{id}", controllers.GetServicioByID).Methods("GET")
	r.HandleFunc("/servicios", controllers.CreateServicio).Methods("POST")
	r.HandleFunc("/servicios/{id}", controllers.UpdateServicio).Methods("PUT")
	r.HandleFunc("/servicios/{id}", controllers.DeleteServicio).Methods("DELETE")
}
