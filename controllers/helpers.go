package controllers

import (
	"encoding/json"
	"net/http"
)

//Helper respuesta JSON
func respondJSON(w http.ResponseWriter, status int, payload interface{}) { //payload es la data que se va a enviar
	w.Header().Set("Content-Type", "application/json") //establecer el tipo de contenido a JSON
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload) //codificar el payload a JSON y escribirlo en la respuesta
}
