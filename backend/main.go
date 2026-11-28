package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)


func main() {
	dbURL := "postgres://todo:todo@localhost:5432/todo"
	if err := connectDB(dbURL) ; err != nil {
	log.Fatal(err) // if the database is unreachable, ther server shouldnt start at all, so print the error and exit
	}
	defer db.Close() // closes all pooled connection when main returns
	log.Println("Connected to database")


	r := chi.NewRouter()                // creates empty router
	r.Get("/api/health", healthHandler) // when GET /api/health comes in, call healthHandler
	r.Get("/api/hello/{name}", helloHandler)
	r.Get("/api/tasks", listTasks)

	r.Post("/api/tasks", createTask)

	r.Patch("/api/tasks/{id}", updateTask)

	r.Delete("/api/tasks/{id}", deleteTask)

	log.Println("Listening on http://localhost:8080") // to know server started
	log.Fatal(http.ListenAndServe(":8080", r))        // actually runs the server
	// opens port 8080 and waits for requests. each request that comes in is passed to r, the router, which picks the right handler function
	// never returns, the server itself just runs
	// only returns something if something goes wrong. .Fatal() prints that error and exits the program
}
