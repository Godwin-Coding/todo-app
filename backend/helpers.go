package main

import (
	"encoding/json"
	"log"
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

func serverError(w http.ResponseWriter, err error) {
	// helper function to deal with server errors
	log.Printf("internal error: %v", err)                                                             // writes the real error to the terminal for debugging
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"}) // client only gets generic message, should never get the database error or else itll reveal database structure to attackers
}
