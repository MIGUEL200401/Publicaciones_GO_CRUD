package main

import (
	"log"
	"net/http"
	"os"

	"Publicaciones_GO_CRUD/config"
	"Publicaciones_GO_CRUD/routes"

	"github.com/gorilla/mux"
)

// middleware CORS
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//permiten cualquier origen de la peticion
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB() //conectar DB

	//RUTAS DE LA API
	r := mux.NewRouter()
	routes.RegisterEstadoPublicacionRoutes(r)   //registrar rutas de estado publicacion
	routes.RegisterPublicacionRoutes(r)          //registrar rutas de publicacion
	routes.RegisterImagenPublicacionRoutes(r)    //registrar rutas de imagen publicacion
	routes.RegisterSubCategoriaRoutes(r)         //registrar rutas de sub categoria
	routes.RegisterPublicacionCategoriaRoutes(r) //registrar rutas de publicacion categoria
	routes.RegisterBienFisicoRoutes(r)           //registrar rutas de bien fisico
	routes.RegisterServicioRoutes(r)             //registrar rutas de servicio
	routes.RegisterBienDigitalRoutes(r)          //registrar rutas de bien digital
	routes.RegisterFavoritoRoutes(r)             //registrar rutas de favorito

	port := os.Getenv("INSCRIPCION_CRUD_HTTP_PORT")
	if port == "" {
		port = "8083"
	}

	log.Println("servidor corriendo en el puerto", port)
	http.ListenAndServe(":"+port, enableCORS(r))
}
