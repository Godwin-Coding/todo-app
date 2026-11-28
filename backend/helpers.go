package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)


func writeJSON(w http.ResponseWriter, status int, data any) {
	//helper function to write JSON messages
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func parseID(r *http.Request) (int, error) {
	// return (int, error) ; helper function to convert url id into an integer
	idString := chi.URLParam(r, "id")
	return strconv.Atoi(idString) // from string convert libarary, called ASCII to integer on id_string, returns the id and an error (can be nil if no error, will have error if id_string isnt actually something that can be converted into an integer)
}
