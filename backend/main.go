package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
)
// a struct is like a python class with only properties, so new variables can have this type
// field starting with capital letters is a public variable, so the JSON encoder can see them. cannot see if its lowercase
// because we have to make them uppercase, in the json, their keys will be in caps too, so we have that extra `json: __ ` entry so that in the json, they are formatted like how we want, i.e. instead of "ID": 1, itll be "id":1
type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
}
// declaration of global variables to be used by all handlers
// 
var (
	tasks = []Task{} // []Task is like a resizable list, of Task datatypes. {} is the intitial value, which is empty
	nextID = 1 // dont need to declare the int type because it can be inferred inside the var 
	mu sync.Mutex // special "lock" which enables requests to be handled one at a time without clashes and corruption. by default, it has a zero value of being in an unlocked state, so a request can come in and be processed
)

// handler to handle the health of the program
//
//	all handlers have the same default boilerplate format
//	w = where to write the response
//	r = the incoming requrest
// 		note: we have * next to the datatype for r, i.e. *http.Request as we make the r parameter a pointer to the original data, not a copy that we are passing into the method. this enables us to mutate the original data and enables better performance at a larger scale
//	we play with w and r using different methods

// GET /api/tasks
func listTasks(w http.ResponseWriter, r *http.Request) {
	//handler that lists all current tasks
	mu.Lock() // new requests comes in when the method is called, lock so that no other request can come in yet until we handle the current one
	defer mu.Unlock() // unlock when the function returns so that we can accept the next request
	writeJSON(w, http.StatusOK, tasks)
}

// POST /api/tasks body: {"title": "Learn Go"}
func createTask(w http.ResponseWriter, r *http.Request) {
	// handler that creates tasks

	// step 1. decode: read the JSON body into a struc

	// new variable "input" created with a struct of just the Title. this is the candidate task that is seeking to be added. the client wont hcoose the id and whether its done or not, so we omit those. the only thing they can customise is the title of the task itself
	// after creation, an address of `  input = {Title: "" }  ` just exists in memory, waiting for something to be assigned to it
	var input struct {
		Title string `json:"title"`
	}

	// r.Body is the raw JSON text the client sent, eg {"title": "Learn Go"}
	// json.NewDecoder(r.Body) creates a decoder object that reads from that response body, hence r.Body
	// .Decode(&input) parses the text and writes the value straight into input without creating a copy, so after this input is like ` input = { Title: "Learn Go" }  `
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// step 2. validate

	// so the json the client made is valid and is saved into our input variable, next we have to check if there's every a title to begin with
	if input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is requried"})
		return
	}

	// step 3. if everything is ok, then make the task

	// lock only now because decoding and validating dont touch shared data. we want to let the requests wait for as little as possible
	mu.Lock()
	defer mu.Unlock()
	task := Task{ID: nextID, Title: input.Title, Done: false}
	nextID++
	tasks = append(tasks, task) // append returns the object

	// step 4. make the JSON response
	writeJSON(w, http.StatusCreated, task) // 201 = "created"
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	//helper functioin to write JSON messages
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	//handler that writes a JSON message showing current health of the site
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	//handler that writes a JSON message of "Hello, <user>"
	name := chi.URLParam(r, "name")
	message := "Hello, " + name
	writeJSON(w, http.StatusOK, map[string]string{"message": message})
}

func main() {
	r := chi.NewRouter()                // creates empty router
	r.Get("/api/health", healthHandler) // when GET /api/health comes in, call healthHandler
	r.Get("/api/hello/{name}", helloHandler)
	r.Get("/api/tasks", listTasks)

	r.Post("/api/tasks", createTask)


	log.Println("Listening on http://localhost:8080") // to know server started
	log.Fatal(http.ListenAndServe(":8080", r))        // actually runs the server
	// opens port 8080 and waits for requests. each request that comes in is passed to r, the router, which picks the right handler function
	// never returns, the server itself just runs
	// only returns something if something goes wrong. .Fatal() prints that error and exits the program
}
