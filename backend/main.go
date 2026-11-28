package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// handler to handle the health of the program
//
//	all handlers have the same default boilerplate format
//	w = where to write the response
//	r = the incoming requrest
//	we play with w and r using different methods
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	message := "Hello, " + name
	writeJSON(w, http.StatusOK, map[string]string{"message": message})
}

func main() {
	r := chi.NewRouter()                // creates empty router
	r.Get("/api/health", healthHandler) // when GET /api/health comes in, call healthHandler
	r.Get("/api/hello/{name}", helloHandler)

	log.Println("Listening on http://localhost:8080") // to know server started
	log.Fatal(http.ListenAndServe(":8080", r))        // actually runs the server
	// opens port 8080 and waits for requests. each request that comes in is passed to r, the router, which picks the right handler function
	// never returns, the server itself just runs
	// only returns something if something goes wrong. .Fatal() prints that error and exits the program
}
