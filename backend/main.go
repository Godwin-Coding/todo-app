package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
)

// a struct is like a python class with only properties, so new variables can have this type
// field starting with capital letters is a public variable, so the JSON encoder can see them. cannot see if its lowercase
// because we have to make them uppercase, in the json, their keys will be in caps too, so we have that extra `json: __ ` entry so that in the json, they are formatted like how we want, i.e. instead of "ID": 1, itll be "id":1
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// declaration of global variables to be used by all handlers
var (
	tasks  = []Task{} // temporary "database" []Task is like a resizable list, of Task datatypes. {} is the intitial value, which is empty
	nextID = 1        // dont need to declare the int type because it can be inferred inside the var
	mu     sync.Mutex // special "lock" which enables requests to be handled one at a time without clashes and corruption. by default, it has a zero value of being in an unlocked state, so a request can come in and be processed
)

// all handlers have the same default boilerplate format
// w = where to write the response
// r = the incoming requrest
//
//	note: we have * next to the datatype for r, i.e. *http.Request as we make the r parameter a pointer to the original data, not a copy that we are passing into the method. this enables us to mutate the original data and enables better performance at a larger scale
//
// we play with w and r using different methods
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

// GET /api/tasks
func listTasks(w http.ResponseWriter, r *http.Request) {
	//handler that lists all current tasks
	mu.Lock()         // new requests comes in when the method is called, lock so that other requests wait for the current request to be handled first
	defer mu.Unlock() // unlock when the function returns so that we can accept the next request
	writeJSON(w, http.StatusOK, tasks)
}

// POST /api/tasks 		body: {"title": "Learn Go"}
func createTask(w http.ResponseWriter, r *http.Request) {
	// handler that creates tasks

	// step 1. decode: read the JSON body into a struc

	// new variable "input" created with a struct of just the Title. this is the candidate task that is seeking to be added. the client wont hcoose the id and whether its done or not, so we omit those. the only thing they can customise is the title of the task itself
	// after creation `  input = {Title: "" }  ` just exists in memory, waiting for something to be assigned to it
	var input struct {
		Title string `json:"title"`
	}

	// r.Body is the raw JSON text the client sent, eg {"title": "Learn Go"}
	// json.NewDecoder(r.Body) creates a decoder object that reads from that request body, hence r.Body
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

// DELETE /api/tasks/{id}
func deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	mu.Lock()
	defer mu.Unlock()

	for i, t := range tasks {
		// like `  for i, t in enumeratetasks):  ` in python
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...) // append to everything before i in the tasks database, the individual elements from tasks[i+1] onwards inclusive -- ... is like the * operator in python where it unpacks, so its unpacking the elements in tasks[i+1:] and appending them to tasks[:i]
			w.WriteHeader(http.StatusNoContent)       // something like writeJSON, just that we have no body in the message, we just want the client to know that everything is ok
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
}

// PATCH /api/tasks/{id}		body: {"done": true}
func updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var input struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
		// we use pointers for the types here because we want them to point to what the client inputs in r.Body. without the usage of pointers, if the client doesn't pass in for eg a value for Done, then Go will automatically assign the zero-value which is Done = false for the input, and we will then not know if Done is set as false by the client or by Go. By having pointers, if the client didn't pass in a value for Done, the pointer will point to nothing and will have the value of ` nil `, and we can distinguish properly
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if input.Title != nil && *input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title cannot be empty"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, t := range tasks {
		if t.ID == id {
			if input.Title != nil { // input.Title is a pointer itself, which can either have a value of nil or some value which we need to unpack
				tasks[i].Title = *input.Title //unpack the value of the pointer with *
			}
			if input.Done != nil {
				tasks[i].Done = *input.Done
			}
			writeJSON(w, http.StatusOK, tasks[i]) // need to show the updated version of the task
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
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

	r.Patch("/api/tasks/{id}", updateTask)

	r.Delete("/api/tasks/{id}", deleteTask)

	log.Println("Listening on http://localhost:8080") // to know server started
	log.Fatal(http.ListenAndServe(":8080", r))        // actually runs the server
	// opens port 8080 and waits for requests. each request that comes in is passed to r, the router, which picks the right handler function
	// never returns, the server itself just runs
	// only returns something if something goes wrong. .Fatal() prints that error and exits the program
}
