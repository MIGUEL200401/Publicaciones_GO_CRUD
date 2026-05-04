package routes

import (
	"Publicaciones_GO_CRUD/controllers"

	"github.com/gorilla/mux"
)

// Registro de rutas para la tabla Favorito
func RegisterFavoritoRoutes(r *mux.Router) {
	r.HandleFunc("/favoritos", controllers.GetAllFavorito).Methods("GET")
	r.HandleFunc("/favoritos/{id}", controllers.GetFavoritoByID).Methods("GET")
	r.HandleFunc("/favoritos", controllers.CreateFavorito).Methods("POST")
	r.HandleFunc("/favoritos/{id}", controllers.UpdateFavorito).Methods("PUT")
	r.HandleFunc("/favoritos/{id}", controllers.DeleteFavorito).Methods("DELETE")
}
