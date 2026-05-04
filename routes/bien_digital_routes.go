package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla BienDigital
func RegisterBienDigitalRoutes(r *mux.Router) {
	r.HandleFunc("/bienes-digitales", controllers.GetAllBienDigital).Methods("GET")
	r.HandleFunc("/bienes-digitales/{id}", controllers.GetBienDigitalByID).Methods("GET")
	r.HandleFunc("/bienes-digitales", controllers.CreateBienDigital).Methods("POST")
	r.HandleFunc("/bienes-digitales/{id}", controllers.UpdateBienDigital).Methods("PUT")
	r.HandleFunc("/bienes-digitales/{id}", controllers.DeleteBienDigital).Methods("DELETE")
}
