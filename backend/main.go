package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// handler to handle the health of the program
// 		all handlers have the same default boilerplate format
// 		w = where to write the response
//		r = the incoming requrest
// 		we play with w and r using different methods

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // "set response headers' content type to have JSON body types"
	w.WriteHeader(http.StatusOK)                       // status 200 == success
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	// turn the Go map {"status": "ok"} into JSON text and write it into the response
	// map[string]string is Go's version of a Python dict where both keys and values are strings
}

func main() {
	r := chi.NewRouter()                // creates empty router
	r.Get("/api/health", healthHandler) // when GET /api/health comes in, call healthHandler

	log.Println("Listening on http://localhost:8080") // to know server started
	log.Fatal(http.ListenAndServe(":8080", r))         // actually runs the server
	// opens port 8080 and waits for requests. each request that comes in is passed to r, the router, which picks the right handler function
	// never returns, the server itself just runs
	// only returns something if something goes wrong. .Fatal() prints that error and exists the program
}
